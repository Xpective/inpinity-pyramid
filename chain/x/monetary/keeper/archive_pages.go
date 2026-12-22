package keeper

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

const ArchivePagesSchema="inpinity.monetary-archive-pages.v1"
const archivePageDomain="inpinity.monetary-archive-page.v1"
const maxPageBytes=1024*1024
const maxPageRows=256
const maxPages=20000

// PageManifest authenticates the exact ordered row stream relative to an
// independently retained manifest pin. The original V1 archive pin is
// also retained, so segmentation cannot bypass ImportStore validation.
// This first transport format deliberately retains all V1 store limits;
// it is not a streaming SDK export or an independent AppHash proof.
type PageManifest struct{
 Schema,ArchiveSHA256 string
 Header StoreArchive
 Rows,Pages int
 TailSHA256 string
}
type ArchivePage struct{
 ArchiveSHA256,PreviousSHA256 string
 Index int
 Rows []ArchiveRow
}

func pageDigest(domain string,raw []byte)string{
 h:=sha256.New();h.Write([]byte(domain+"\x00"));h.Write(raw)
 return hex.EncodeToString(h.Sum(nil))
}
func decodeCanonical(raw []byte,limit int,out any)error{
 if len(raw)==0||len(raw)>limit{return fmt.Errorf("archive page encoding size")}
 if err:=json.Unmarshal(raw,out);err!=nil{return err}
 encoded,err:=json.Marshal(out)
 if err!=nil||!bytes.Equal(encoded,raw){return fmt.Errorf("noncanonical archive page encoding")}
 return nil
}

// ExportStorePages first validates the bounded exact archive, then
// creates independently transportable row pages in canonical order.
// Page limits count both serialized bytes and rows. No state writes.
func(k Keeper) ExportStorePages(ctx sdk.Context,rowsPerPage int)([]byte,string,[][]byte,error){
 fail:=func(err error)([]byte,string,[][]byte,error){return nil,"",nil,err}
 if rowsPerPage<1||rowsPerPage>maxPageRows{return fail(fmt.Errorf("archive page row budget"))}
 raw,archivePin,err:=k.ExportStore(ctx);if err!=nil{return fail(err)}
 var full StoreArchive
 if err=decodeCanonical(raw,maxArchiveBytes,&full);err!=nil{return fail(err)}
 header:=full;header.Rows=nil
 m:=PageManifest{Schema:ArchivePagesSchema,ArchiveSHA256:archivePin,Header:header,Rows:len(full.Rows)}
 pages:=[][]byte{};previous:=archivePin
 for i:=0;i<len(full.Rows);{
  end:=i+rowsPerPage;if end>len(full.Rows){end=len(full.Rows)}
  var page []byte
  for{
   page,err=json.Marshal(ArchivePage{ArchiveSHA256:archivePin,PreviousSHA256:previous,Index:len(pages),Rows:full.Rows[i:end]})
   if err!=nil{return fail(err)}
   if len(page)<=maxPageBytes{break}
   if end-i==1{return fail(fmt.Errorf("archive row exceeds page budget"))}
   end=i+(end-i)/2
  }
  if len(pages)==maxPages{return fail(fmt.Errorf("archive page count"))}
  pages=append(pages,page);previous=pageDigest(archivePageDomain,page);i=end
 }
 m.Pages=len(pages);m.TailSHA256=previous
 manifest,err:=json.Marshal(m);if err!=nil{return fail(err)}
 if len(manifest)>maxPageBytes{return fail(fmt.Errorf("archive manifest budget"))}
 return manifest,pageDigest(ArchivePagesSchema,manifest),pages,nil
}

// ReassembleStorePages verifies exact page count, links, ordering, row
// limits and original V1 pin. Caller must obtain manifestPin separately.
// No partial archive is returned on missing/corrupted pages.
func ReassembleStorePages(manifest []byte,manifestPin string,pages [][]byte)([]byte,string,error){
 fail:=func(err error)([]byte,string,error){return nil,"",err}
 if len(manifest)==0||len(manifest)>maxPageBytes||!validBurnID(manifestPin)||
  pageDigest(ArchivePagesSchema,manifest)!=manifestPin{return fail(fmt.Errorf("archive manifest pin or size"))}
 var m PageManifest
 if err:=decodeCanonical(manifest,maxPageBytes,&m);err!=nil{return fail(err)}
 if m.Schema!=ArchivePagesSchema||m.Header.Schema!=StoreArchiveSchema||m.Header.Rows!=nil||
  !validBurnID(m.ArchiveSHA256)||!validBurnID(m.TailSHA256)||m.Rows<1||m.Rows>maxArchiveRows||
  m.Pages<1||m.Pages>maxPages||m.Pages!=len(pages)||m.Pages>m.Rows{
  return fail(fmt.Errorf("archive manifest shape or page count"))
 }
 doc:=m.Header;doc.Rows=make([]ArchiveRow,0,m.Rows)
 previous:=m.ArchiveSHA256
 var prior []byte
 size:=0
 for i,raw:=range pages{
  var page ArchivePage
  if err:=decodeCanonical(raw,maxPageBytes,&page);err!=nil{return fail(err)}
  if page.Index!=i||page.ArchiveSHA256!=m.ArchiveSHA256||page.PreviousSHA256!=previous||
   len(page.Rows)==0||len(page.Rows)>maxPageRows||len(page.Rows)>m.Rows-len(doc.Rows){
   return fail(fmt.Errorf("archive page identity or link"))
  }
  for _,row:=range page.Rows{
   size+=len(row.Key)+len(row.Value)
   if size>maxArchiveBytes/2||!validArchiveKey(row.Key)||len(row.Value)==0||len(row.Value)>200000||
    (prior!=nil&&bytes.Compare(prior,row.Key)>=0){return fail(fmt.Errorf("archive page row order or budget"))}
   doc.Rows=append(doc.Rows,row);prior=row.Key
  }
  previous=pageDigest(archivePageDomain,raw)
 }
 if len(doc.Rows)!=m.Rows||previous!=m.TailSHA256{return fail(fmt.Errorf("archive page tail or row count"))}
 raw,err:=json.Marshal(doc);if err!=nil{return fail(err)}
 if len(raw)>maxArchiveBytes||archiveDigest(raw)!=m.ArchiveSHA256{return fail(fmt.Errorf("reconstructed archive pin mismatch"))}
 return raw,m.ArchiveSHA256,nil
}

// ImportStorePages retains the existing empty-target, bank backing and
// full invariant checks. Reconstruction occurs before any store writes.
func(k Keeper) ImportStorePages(ctx sdk.Context,manifest []byte,pin string,pages [][]byte)error{
 raw,archivePin,err:=ReassembleStorePages(manifest,pin,pages);if err!=nil{return err}
 return k.ImportStore(ctx,raw,archivePin)
}
