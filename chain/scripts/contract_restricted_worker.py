"""Execute a tiny integer-expression language derived from Python syntax.
Never compile/eval/exec community source. Not an arbitrary Python/VM sandbox.
Only this trusted interpreter runs in the child process.
"""
import ast
import json
import operator
import sys

MAX=(1<<255)-1
OPS={ast.Add:operator.add,ast.Sub:operator.sub,ast.Mult:operator.mul,ast.FloorDiv:operator.floordiv,ast.Mod:operator.mod}


def integer(v):
    if type(v) is not int or not -MAX<=v<=MAX:raise ValueError('integer bound')
    return v


def evaluate(source,inputs):
    if type(source) is not str or len(source.encode('utf-8'))>8192 or type(inputs) is not dict or len(inputs)>16:
        raise ValueError('worker input budget')
    tree=ast.parse(source,mode='exec')
    if len(list(ast.walk(tree)))>128 or len(tree.body)!=1 or type(tree.body[0]) is not ast.FunctionDef:
        raise ValueError('single function required')
    f=tree.body[0];a=f.args
    if f.name!='compute' or f.decorator_list or f.returns or f.type_comment or getattr(f,'type_params',[]) or a.posonlyargs or a.kwonlyargs or a.defaults or a.kw_defaults or a.vararg or a.kwarg or len(f.body)!=1 or type(f.body[0]) is not ast.Return:
        raise ValueError('restricted compute function required')
    names=[x.arg for x in a.args]
    if len(names)!=len(set(names)) or set(names)!=set(inputs) or any(x.annotation or x.type_comment for x in a.args):raise ValueError('input names')
    env={k:integer(v) for k,v in inputs.items()}
    def walk(n,depth=0):
        if depth>16:raise ValueError('expression depth')
        if type(n) is ast.Constant:return integer(n.value)
        if type(n) is ast.Name and n.id in env:return env[n.id]
        if type(n) is ast.UnaryOp and type(n.op) in (ast.UAdd,ast.USub):
            v=walk(n.operand,depth+1);return integer(v if type(n.op) is ast.UAdd else -v)
        if type(n) is ast.BinOp and type(n.op) in OPS:return integer(OPS[type(n.op)](walk(n.left,depth+1),walk(n.right,depth+1)))
        raise ValueError('unsupported expression')
    return walk(f.body[0].value)


def main():
    import resource
    resource.setrlimit(resource.RLIMIT_CPU,(1,1))
    resource.setrlimit(resource.RLIMIT_AS,(128*1024*1024,128*1024*1024))
    resource.setrlimit(resource.RLIMIT_FSIZE,(0,0))
    resource.setrlimit(resource.RLIMIT_CORE,(0,0))
    try:
        raw=sys.stdin.buffer.read(32769)
        if len(raw)>32768:raise ValueError('request bound')
        request=json.loads(raw)
        if set(request)!={'source','inputs'}:raise ValueError('request fields')
        print(json.dumps({'ok':True,'output':evaluate(request['source'],request['inputs'])}))
    except (ValueError,TypeError,SyntaxError,ArithmeticError,RecursionError,MemoryError):
        print('{"ok":false}')

if __name__=='__main__':main()
