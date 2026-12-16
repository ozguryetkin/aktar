"""Checks that every web/i18n/*.json has the same keys, placeholders and HTML tags as en.json."""
import json,re,glob,os
import sys
d=os.path.join(os.path.dirname(os.path.abspath(__file__)),'..','web','i18n')+os.sep
base=json.load(open(d+'en.json',encoding='utf-8'))
ph=lambda s:sorted(re.findall(r'\{\w+\}',s))
bad=0
for f in sorted(glob.glob(d+'*.json')):
    c=os.path.basename(f)[:-5]
    try: j=json.load(open(f,encoding='utf-8'))
    except Exception as e: print(c,'INVALID',e); bad+=1; continue
    miss=set(base)-set(j); extra=set(j)-set(base)
    if miss or extra: print(c,'missing',miss,'extra',extra); bad+=1
    for k in base:
        if k in j and ph(base[k])!=ph(j[k]): print(c,k,'placeholder',ph(base[k]),ph(j[k])); bad+=1
        if k in j and k.endswith('_h') and sorted(re.findall(r'</?\w+>',base[k]))!=sorted(re.findall(r'</?\w+>',j[k])): print(c,k,'tags'); bad+=1
print(len(glob.glob(d+'*.json')),'files; problems:',bad)
sys.exit(1 if bad else 0)
