import re, sys, json
lines = open(sys.argv[1]).read().split('\n')[5913:6582]
grade = None; eixo = None; cog = None; page = None
cells = {}  # (grade,eixo,cog) -> list
cur = None
skip = re.compile(r'^(SISTEMA DE AVALIAÇÃO|DOCUMENTOS DE REFERÊNCIA|VERSÃO 1\.0|\d{1,3}$|EIXO $|EIXO$|COGNITIVO$|EIXO COGNITIVO|QUADRO|Matriz de Referência para os Testes|Cognitivos do Saeb|Fonte|\(continua)')
for raw in lines:
    s = raw.strip()
    m = re.match(r'=====PAGE (\d+)', s)
    if m: page = int(m.group(1)); cur = None; continue
    if not s: continue
    m = re.match(r'EIXO DO CONHECIMENTO (\d): (.*)', s)
    if m: eixo = int(m.group(1)); cur = None; continue
    if s in ('5º ano', '9º ano'): grade = int(s[0]); continue
    if s in ('A', 'B', 'C'): cog = s; cur = None; continue
    if re.match(r'^\d{1,2}\.$', s):
        cur = {'n': int(s[:-1]), 'page': page, 'text': []}
        cells.setdefault((grade, eixo, cog), []).append(cur); continue
    m = re.match(r'^(\d{1,2})\.\s+(.+)$', s)
    if m and cur is None or (m and len(s) > 4 and cur is not None and s.startswith(f"{(cur['n']+1)}.")):
        cur = {'n': int(m.group(1)), 'page': page, 'text': [m.group(2)]}
        cells.setdefault((grade, eixo, cog), []).append(cur); continue
    if skip.match(s): continue
    if cur is not None: cur['text'].append(s)
out = []
for (g, e, c), items in sorted(cells.items()):
    out.append({'grade': g, 'eixo': e, 'cog': c, 'page': items[0]['page'],
                'examples': [re.sub(r'\s+', ' ', ' '.join(i['text'])).strip() for i in items],
                'nums': [i['n'] for i in items]})
json.dump(out, open(sys.argv[2], 'w'), ensure_ascii=False, indent=1)
for o in out: print(o['grade'], o['eixo'], o['cog'], o['page'], o['nums'])
