"""Restricted Unique sharing; trusted host boundary, not a public catalogue.

The host authenticates the session and resolves current committed native Citizen
eligibility (including custody) at every call. This module cannot authenticate
chain state, a wallet, or a stale/malicious host. No shared key is given to users.
Never send Unique source to the public index, archive or model training pipeline.
"""
import json
import os
import re
import stat
from pathlib import Path
from contextlib import closing
import sqlite3

from contract_community_library import _connection, _json, _id
from contract_code_genome import seal_private, open_private
from contract_harmony import digest, pin, require

SCHEMA = 'inpinity.unique-citizen.study.v1'
YEAR = 365 * 86400
DEPOSIT = 10**21  # existing native 1000 INPI at 18 decimals
DENOM = 'uinpi'
MAX_TEXT = 65536


def _owner(value):
    return type(value) is str and re.fullmatch('[a-f0-9]{40}', value) is not None


def _private_path(path, existing=True):
    p = Path(path)
    require(p.parent.is_dir() and not p.parent.is_symlink() and p.parent.stat().st_mode & 0o077 == 0,
            'trusted private service directory required')
    if existing:
        require(not p.is_symlink() and p.is_file() and p.stat().st_mode & 0o077 == 0, 'private database required')
    return p


def create(path):
    path = _private_path(path, False)
    fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    os.close(fd)
    with closing(sqlite3.connect(path)) as c:
        c.executescript('''
        CREATE TABLE unique_revisions(item TEXT NOT NULL, revision INTEGER NOT NULL,
            owner TEXT NOT NULL, previous TEXT NOT NULL, envelope_pin TEXT NOT NULL UNIQUE,
            envelope TEXT NOT NULL, PRIMARY KEY(item,revision));
        CREATE TABLE unique_heads(item TEXT PRIMARY KEY, revision INTEGER NOT NULL,
            active INTEGER NOT NULL CHECK(active IN (0,1)),
            FOREIGN KEY(item,revision) REFERENCES unique_revisions(item,revision));
        ''')
        c.commit()


def _document(doc):
    require(type(doc) is dict and set(doc) == {'kind','title','source','visibility','share_consent'}
            and doc['visibility']=='unique' and doc['share_consent'] is True
            and doc['kind'] in ('prompt','script','bundle'), 'explicit Unique consent required')
    for key,limit in (('title',160),('source',MAX_TEXT)):
        s=doc[key]
        require(type(s) is str and s.strip() and '\x00' not in s and len(s.encode('utf-8'))<=limit, 'Unique content bounds')
    return doc


class UniqueService:
    """Trusted local service API. Never expose DB/key or host injection to clients.

    resolve(session) must derive the authenticated owner from the session and
    read current verified committed chain state, not accept client assertions.
    Returning eligibility from an old snapshot is a host security failure.
    """
    def __init__(self, path, key, chain_id, genesis_hash, resolve):
        require(type(key) is bytes and len(key)==32 and _id(chain_id) and pin(genesis_hash)
                and callable(resolve), 'trusted service configuration')
        self.path=_private_path(path); self._key=key
        self.chain_id=chain_id; self.genesis_hash=genesis_hash; self._resolve=resolve

    def _identity(self, session, qualified=True):
        view=self._resolve(session)
        require(type(view) is dict and set(view)=={'owner','chain_id','genesis_hash','height','app_hash',
                'block_time','lock_since','vault_units','denom','eligible'} and _owner(view['owner'])
                and view['chain_id']==self.chain_id and view['genesis_hash']==self.genesis_hash
                and pin(view['app_hash']) and type(view['height']) is int and view['height']>0
                and type(view['block_time']) is int and view['block_time']>0, 'authenticated current native view required')
        if qualified:
            units=view['vault_units']; since=view['lock_since']
            require(view['eligible'] is True and view['denom']==DENOM
                    and type(units) is str and re.fullmatch('0|[1-9][0-9]{0,77}',units) is not None
                    and DEPOSIT<=int(units)<2**256 and type(since) is int
                    and 0<since<=view['block_time']-YEAR, 'Unique access requires current mature Citizen')
        return view

    def _recheck(self, session, first, qualified=True):
        again=self._identity(session,qualified)
        require(again['owner']==first['owner'] and again['height']>=first['height']
                and again['block_time']>=first['block_time']
                and (again['height']!=first['height'] or again['app_hash']==first['app_hash']), 'session or committed view changed')

    def _current(self,c,item):
        return c.execute('SELECT r.*,h.active FROM unique_heads h JOIN unique_revisions r ON r.item=h.item AND r.revision=h.revision WHERE h.item=?',(item,)).fetchone()

    def _record(self,row):
        scope=dict(owner=row['owner'],project=row['item'],revision=row['revision'])
        value=json.loads(open_private(json.loads(row['envelope']),row['envelope_pin'],scope,self._key))
        require(type(value) is dict and set(value) in ({'schema','previous','document'}, {'schema','previous','document','fork'}) and value['schema']==SCHEMA
                and value['previous']==row['previous'], 'Unique revision integrity')
        fork=value.get('fork')
        require(fork is None or (type(fork) is dict and set(fork)=={'item','revision','envelope_pin'} and pin(fork['item']) and pin(fork['envelope_pin']) and type(fork['revision']) is int and fork['revision']>0), 'Unique fork binding')
        _document(value['document'])
        return value

    def _decode(self,row):
        return self._record(row)['document']

    def share(self,session,document,item=None,previous='',fork=None):
        first=self._identity(session); doc=_document(document)
        require(item is None or pin(item),'Unique item identity')
        require(previous=='' or pin(previous),'Unique previous identity')
        new=item is None
        require(fork is None or (new and type(fork) is dict and set(fork)=={'item','envelope_pin'} and pin(fork['item']) and pin(fork['envelope_pin'])), 'Unique fork request')
        item=os.urandom(32).hex() if new else item
        with _connection(_private_path(self.path),True) as c:
            old=self._current(c,item)
            if new:
                require(old is None and previous=='','initial Unique revision')
                rev=1
                if fork is not None:
                    parent=self._current(c,fork['item'])
                    require(parent is not None and parent['active']==1 and parent['envelope_pin']==fork['envelope_pin'], 'Unique fork source unavailable')
                    require(self._decode(parent)['kind']==doc['kind'], 'Unique fork kind mismatch')
                    fork=dict(fork,revision=parent['revision'])
            else:
                require(old is not None and old['active']==1 and old['owner']==first['owner']
                        and old['envelope_pin']==previous,'Unique revision or owner mismatch')
                record=self._record(old); fork=record.get('fork'); rev=old['revision']+1
                require(rev<=1024,'Unique revision capacity')
            scope=dict(owner=first['owner'],project=item,revision=rev)
            envelope=seal_private(_json(dict(schema=SCHEMA,previous=previous,document=doc,fork=fork)),scope,self._key)
            ep=envelope['envelope_pin']
            c.execute('INSERT INTO unique_revisions VALUES(?,?,?,?,?,?)',(item,rev,first['owner'],previous,ep,_json(envelope)))
            c.execute('INSERT INTO unique_heads VALUES(?,?,1) ON CONFLICT(item) DO UPDATE SET revision=excluded.revision',(item,rev))
            self._recheck(session,first)
        return dict(item=item,revision=rev,envelope_pin=ep,visibility='unique',publication_authorized=False)

    def list(self,session,after='',limit=25):
        first=self._identity(session)
        require((after=='' or pin(after)) and type(limit) is int and 1<=limit<=100,'Unique pagination')
        with _connection(_private_path(self.path)) as c:
            rows=c.execute('SELECT r.* FROM unique_heads h JOIN unique_revisions r ON r.item=h.item AND r.revision=h.revision WHERE h.active=1 AND h.item>? ORDER BY h.item LIMIT ?', (after,limit+1)).fetchall()
            items=[]
            for row in rows[:limit]:
                d=self._decode(row)
                items.append(dict(item=row['item'],revision=row['revision'],envelope_pin=row['envelope_pin'],kind=d['kind'],title=d['title']))
            self._recheck(session,first)
        return dict(items=items,next_after=items[-1]['item'] if len(rows)>limit else None,visibility='unique')

    def context(self,session,item,expected):
        first=self._identity(session)
        require(pin(item) and pin(expected),'Unique context identity')
        with _connection(_private_path(self.path)) as c:
            row=self._current(c,item)
            require(row is not None and row['active']==1 and row['envelope_pin']==expected,'Unique source unavailable')
            doc=self._decode(row)
            self._recheck(session,first)
        return dict(item=item,revision=row['revision'],envelope_pin=expected,document=doc,
                    trust='untrusted-source-data',visibility='unique',execution_authorized=False,
                    public_index_authorized=False,training_authorized=False,payment_authorized=False)

    def withdraw(self,session,item,expected):
        # Authenticated owners can revoke their own content even after expiry;
        # this endpoint returns no source, title or catalogue membership.
        first=self._identity(session,False)
        require(pin(item) and pin(expected),'Unique withdrawal identity')
        with _connection(_private_path(self.path),True) as c:
            row=self._current(c,item)
            require(row is not None and row['active']==1 and row['owner']==first['owner']
                    and row['envelope_pin']==expected,'Unique withdrawal denied')
            c.execute('UPDATE unique_heads SET active=0 WHERE item=?',(item,))
            self._recheck(session,first,False)

    def dna(self,session,item,expected):
        """Current qualified readers can inspect encrypted revision lineage, not old source."""
        first=self._identity(session)
        require(pin(item) and pin(expected),'Unique DNA identity')
        with _connection(_private_path(self.path)) as c:
            head=self._current(c,item)
            require(head is not None and head['active']==1 and head['envelope_pin']==expected,'Unique source unavailable')
            rows=c.execute('SELECT * FROM unique_revisions WHERE item=? ORDER BY revision LIMIT 1025',(item,)).fetchall()
            require(len(rows)<=1024 and len(rows)==head['revision'],'Unique DNA history bound')
            previous=''; fork=None; history=[]
            for i,row in enumerate(rows,1):
                record=self._record(row)
                require(row['revision']==i and row['owner']==head['owner'] and row['previous']==previous,'Unique DNA continuity')
                if i==1: fork=record.get('fork')
                require(record.get('fork')==fork,'Unique DNA fork changed')
                previous=row['envelope_pin']; history.append(dict(revision=i,envelope_pin=previous))
            require(previous==expected,'Unique DNA head mismatch')
            if fork is not None:
                origin=c.execute('SELECT * FROM unique_revisions WHERE item=? AND revision=?',(fork['item'],fork['revision'])).fetchone()
                require(origin is not None and origin['envelope_pin']==fork['envelope_pin'],'Unique DNA origin missing')
                self._record(origin)
            self._recheck(session,first)
        return dict(item=item,owner=head['owner'],history=history,fork=fork,visibility='unique',public_index_authorized=False)
