import re, sys, json
txt = open(sys.argv[1]).read()
start = txt.index('\n2N1.1\n')
end = txt.index('6.3.4 Ciências da Natureza', start)
body = txt[start:end]
page = None
out = []
cur = None
code_re = re.compile(r'^([259])([NAGME])([12])\.(\d+)\s*(.*)$')
noise = re.compile(r'^(SISTEMA DE AVALIAÇÃO|DOCUMENTOS DE REFERÊNCIA|VERSÃO 1\.0|\d{1,3}$|EIXOS? D|EIXOS COGNITIVOS|Compreender e aplicar|conceitos e|procedimentos$|Resolver problemas e|argumentar$|[259]º ANO DO|([A-ZÁÉÍÓÚÊÇÃ] ){2,}|[A-ZÁÉÍÓÚÊÇÃ]$|CONHECIMENTO$)')
for line in body.split('\n'):
    m = re.match(r'=====PAGE (\d+)', line)
    if m:
        page = int(m.group(1)); continue
    s = line.strip()
    if not s: continue
    cm = code_re.match(s)
    if cm:
        cur = {'code': f'{cm.group(1)}{cm.group(2)}{cm.group(3)}.{cm.group(4)}', 'page': page, 'text': [cm.group(5)] if cm.group(5) else []}
        out.append(cur); continue
    if noise.match(s):
        continue
    if cur is not None:
        cur['text'].append(s)
for o in out:
    o['text'] = re.sub(r'\s+', ' ', ' '.join(o['text'])).strip()
json.dump(out, open(sys.argv[2], 'w'), ensure_ascii=False, indent=1)
print(len(out), len({o['code'] for o in out}))
