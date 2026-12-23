from pathlib import Path
from array import array
import sys,wave,math
def samples(file):
 with wave.open(str(file),"rb") as f:
  assert f.getframerate()==8000 and f.getnchannels()==1 and f.getsampwidth()==2
  return array("h",f.readframes(f.getnframes()))
root=Path(sys.argv[1])
lang=next((root/"outgoing").glob("*.call")).read_text().split("/clips/")[-1].strip()
assert lang==root.name
sent=samples(root.parent/"clips"/(lang+".wav"))
got=samples(root/"received.wav")
assert len(got)>len(sent)*0.90
def envelope(x):
 return [math.sqrt(sum(a*a for a in x[i:i+160])) for i in range(0,len(x)-159,160)]
a,b=envelope(sent),envelope(got)
def similarity(offset):
 pairs=list(zip(a[max(0,-offset):],b[max(0,offset):]))
 return sum(x*y for x,y in pairs)/max(1,math.sqrt(sum(x*x for x,y in pairs)*sum(y*y for x,y in pairs)))
score=max(similarity(i) for i in range(-35,36))
print(lang,"received seconds",round(len(got)/8000,2),"audio envelope similarity",round(score,3))
assert score>.88
