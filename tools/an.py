import sys, struct, re
from binoracle.loaders import le
from capstone import Cs, CS_ARCH_X86, CS_MODE_32
raw=open('RANDROTT_LE.EXE','rb').read()
img=le.load_image(raw)
segs=[(s.base,bytes(s.data)) for s in img.segments]
def rd(a,n):
    for b,d in segs:
        if b<=a<b+len(d): return d[a-b:a-b+n]
    return b''
def cstr(a):
    s=rd(a,200); return s.split(b'\0')[0].decode('latin1')
md=Cs(CS_ARCH_X86,CS_MODE_32)
def dis(a,n=400,stop_ret=True):
    out=[]
    for i in md.disasm(rd(a,n*8),a):
        out.append(i)
        if len(out)>=n or (stop_ret and i.mnemonic in('ret','retn')): break
    return out
def show(a,n=400,stop=True):
    for i in dis(a,n,stop):
        c=''
        for m in re.findall(r'0x[0-9a-f]{5}',i.op_str):
            v=int(m,16); s=cstr(v)
            if 0x20000<=v and len(s)>=3 and all(32<=ord(ch)<127 or ch in'\n\r' for ch in s): c+='  ; "%s"'%s[:50].replace('\n','\\n')
        print('%06x  %-7s %s%s'%(i.address,i.mnemonic,i.op_str,c))
if __name__=='__main__':
    if len(sys.argv)==1:
        print('entry',hex(img.entry)); 
        for b,d in segs: print('seg',hex(b),hex(len(d)))
        print('unapplied',img.unapplied)
    else:
        show(int(sys.argv[1],16), int(sys.argv[2]) if len(sys.argv)>2 else 400, len(sys.argv)<4)
