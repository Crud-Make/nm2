#!/usr/bin/env python3
"""Raspagem do NM ONE: o que cada tela usa do Supabase, para virar spec do NM 2.0 (decisão 015).

Uso:
  python3 -I scripts/raspa-nm-one.py <pasta-do-nm-one>             índice: uma linha por rota
  python3 -I scripts/raspa-nm-one.py <pasta-do-nm-one> /rota ...   inventário das rotas pedidas

Só lê. Segue os imports a partir da página de cada rota (src/App.tsx) e anota tabela, operação, rpc, edge function,
storage, tempo real e login, com arquivo:linha; nas edge functions chamadas, as tabelas, os serviços externos e as
variáveis de ambiente; nas migrations, onde cada tabela nasce e quantas políticas de RLS tem.
"""
import collections
import pathlib
import re
import subprocess
import sys

LIMITE = 250  # scripts/limite-linhas.sh
BASE = ("src/components/ui/", "src/integrations/", "src/lib/utils.ts")  # casca comum: não entra no módulo
SAI = re.compile(r"^(uazapi-|ai-sales-agent$)")  # WhatsApp não oficial e o agente de lá: o NM 2.0 já tem
ROTA = re.compile(r'<Route\s+path="([^"]+)"\s+element=\{(.*?)\}\s*/>')
IMPORT = re.compile(r"""(?:import|from)\s*\(?\s*['"]((?:@/|\.\.?/)[^'"]+)['"]""")
TABELA = re.compile(r"""\.from\(\s*['"]([\w-]+)['"]""")
OPERACAO = re.compile(r"\.(select|insert|update|upsert|delete)\(")
RPC = re.compile(r"""\.rpc\(\s*['"](\w+)['"]""")
FUNCAO = re.compile(r"""functions\.invoke\(\s*['"]([\w-]+)['"]|/functions/v1/([\w-]+)""")
LOGIN = re.compile(r"supabase\.auth\.(\w+)")
EXTERNO = re.compile(r"https://([a-z0-9.-]+\.[a-z]{2,})")
AMBIENTE = re.compile(r"""Deno\.env\.get\(\s*['"](\w+)['"]""")
INTERNO = ("deno.land", "esm.sh", "supabase.co", "jsr.io", "npmjs")
LE, ESCREVE = "lê", "escreve"


def ler(arquivo):
    return arquivo.read_text(encoding="utf-8", errors="replace")


def linha(texto, pos):
    return texto.count("\n", 0, pos) + 1


def resolver(raiz, origem, alvo):
    base = raiz / "src" / alvo[2:] if alvo.startswith("@/") else (origem.parent / alvo)
    for caminho in (base, *(base.with_name(base.name + ext) for ext in (".tsx", ".ts")),
                    base / "index.tsx", base / "index.ts"):
        if caminho.is_file():
            return caminho.resolve()
    return None


def rotas(raiz):
    app = raiz / "src/App.tsx"
    texto = ler(app)
    saida = []
    for achado in ROTA.finditer(texto):
        componentes = [c for c in re.findall(r"<(\w+)", achado.group(2)) if c not in ("ProtectedRoute", "ExigeArea")]
        origem = re.search(r"""import\s+(?:\{[^}]*\b%s\b[^}]*\}|%s)\s+from\s+['"]([^'"]+)['"]""" % ((componentes[-1],) * 2), texto)
        pagina = resolver(raiz, app, origem.group(1)) if origem else None
        saida.append((achado.group(1), componentes[-1], pagina, "ProtectedRoute" in achado.group(2)))
    return saida


def alcancados(raiz, inicio):
    vistos, fila = set(), [inicio]
    while fila:
        atual = fila.pop()
        if atual in vistos or rel(raiz, atual).startswith(BASE):
            continue
        vistos.add(atual)
        for alvo in IMPORT.findall(ler(atual)):
            proximo = resolver(raiz, atual, alvo)
            if proximo and proximo.suffix in (".ts", ".tsx"):
                fila.append(proximo)
    return vistos


def rel(raiz, caminho):
    return str(caminho.resolve().relative_to(raiz.resolve()))


def usos(raiz, arquivo):
    texto, nome = ler(arquivo), rel(raiz, arquivo)
    uso = collections.defaultdict(list)
    for achado in TABELA.finditer(texto):
        onde = f"{nome}:{linha(texto, achado.start())}"
        if texto[max(0, achado.start() - 80):achado.start()].rstrip().endswith("storage"):
            uso[("storage", achado.group(1))].append(onde)
            continue
        ops = OPERACAO.findall(texto[achado.end():achado.end() + 400].split(";")[0])
        tipo = LE if (ops[:1] or ["select"])[0] == "select" else ESCREVE
        uso[(tipo, achado.group(1))].append(onde)
    for chave, padrao in (("rpc", RPC), ("funcao", FUNCAO), ("login", LOGIN)):
        for achado in padrao.finditer(texto):
            valor = next(g for g in achado.groups() if g)
            uso[(chave, valor)].append(f"{nome}:{linha(texto, achado.start())}")
    if "postgres_changes" in texto:
        uso[("tempo real", "postgres_changes")].append(nome)
    return uso, texto.count("\n") + 1


def edge(raiz, nome):
    pasta = raiz / "supabase/functions" / nome
    arquivos = sorted(pasta.rglob("*.ts")) if pasta.is_dir() else []
    textos = [ler(a) for a in arquivos]
    tudo = "\n".join(textos)
    externos = sorted({h for h in EXTERNO.findall(tudo) if not any(i in h for i in INTERNO)})
    chama = sorted({next(g for g in a if g) for a in FUNCAO.findall(tudo)} - {nome})
    return {"linhas": sum(t.count("\n") + 1 for t in textos), "tabelas": sorted(set(TABELA.findall(tudo))),
            "rpc": sorted(set(RPC.findall(tudo))), "externos": externos, "env": sorted(set(AMBIENTE.findall(tudo))),
            "chama": chama, "existe": bool(arquivos)}


def migrations(raiz):
    criada, politicas = {}, collections.Counter()
    for arquivo in sorted((raiz / "supabase/migrations").glob("*.sql")):
        texto = ler(arquivo).lower()
        for tabela in re.findall(r"create table (?:if not exists )?(?:public\.)?\"?(\w+)", texto):
            criada.setdefault(tabela, arquivo.name)
        politicas.update(re.findall(r"create policy[^;]*?\bon (?:public\.)?\"?(\w+)", texto, re.S))
    return criada, politicas


def juntar(raiz, paginas):
    uso, linhas = collections.defaultdict(list), {}
    for pagina in paginas:
        for arquivo in alcancados(raiz, pagina):
            if rel(raiz, arquivo) in linhas:
                continue
            achados, linhas[rel(raiz, arquivo)] = usos(raiz, arquivo)
            for chave, ondes in achados.items():
                uso[chave] += ondes
    return uso, linhas


def de_tipo(uso, tipo):
    return sorted({nome for (t, nome) in uso if t == tipo})


def indice(raiz):
    print(f"# Raspagem do NM ONE: índice ({commit(raiz)})\n")
    print("| Rota | Tela | Arquivos | Linhas | Acima de 250 | Tabelas | rpc | Edge functions |")
    print("|---|---|---|---|---|---|---|---|")
    for caminho, componente, pagina, _ in rotas(raiz):
        if not pagina:
            print(f"| `{caminho}` | {componente} | página não achada | | | | | |")
            continue
        uso, linhas = juntar(raiz, [pagina])
        tabelas = {n for (t, n) in uso if t in (LE, ESCREVE)}
        print(f"| `{caminho}` | {componente} | {len(linhas)} | {sum(linhas.values())} | "
              f"{sum(1 for n in linhas.values() if n > LIMITE)} | {len(tabelas)} | {len(de_tipo(uso, 'rpc'))} | "
              f"{', '.join(de_tipo(uso, 'funcao')) or '—'} |")


def onde(lista, maximo=4):
    unicos = sorted(set(lista))
    resto = f" e mais {len(unicos) - maximo}" if len(unicos) > maximo else ""
    return ", ".join(f"`{o}`" for o in unicos[:maximo]) + resto


def inventario(raiz, pedidas):
    achadas = [r for r in rotas(raiz) if r[0] in pedidas and r[2]]
    faltam = set(pedidas) - {r[0] for r in achadas}
    if faltam:
        sys.exit(f"rota sem página no src/App.tsx: {', '.join(sorted(faltam))}")
    uso, linhas = juntar(raiz, [r[2] for r in achadas])
    criada, politicas = migrations(raiz)
    print(f"# Raspagem do NM ONE: {', '.join(pedidas)} ({commit(raiz)})\n")
    print("Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.\n")
    print("## Telas\n")
    for caminho, componente, pagina, protegida in achadas:
        print(f"- `{caminho}` → {componente} (`{rel(raiz, pagina)}`){'' if protegida else ', pública'}")
    print(f"\n## Arquivos do front ({len(linhas)}, {sum(linhas.values())} linhas)\n")
    print(f"Acima de {LIMITE} linhas precisam ser quebrados ao entrar no `web/`.\n")
    for nome, total in sorted(linhas.items(), key=lambda item: -item[1]):
        print(f"- `{nome}`: {total}{' ⚠' if total > LIMITE else ''}")
    tabelas = sorted({n for (t, n) in uso if t in (LE, ESCREVE)})
    print(f"\n## Tabelas ({len(tabelas)})\n")
    print("| Tabela | Lê | Escreve | Nasce em | Políticas RLS |")
    print("|---|---|---|---|---|")
    for tabela in tabelas:
        print(f"| `{tabela}` | {onde(uso.get((LE, tabela), [])) or '—'} | {onde(uso.get((ESCREVE, tabela), [])) or '—'} | "
              f"`{criada.get(tabela, 'não achada')}` | {politicas.get(tabela, 0)} |")
    secao(uso, "rpc", "Funções SQL (rpc)")
    secao(uso, "storage", "Storage (buckets)")
    secao(uso, "tempo real", "Tempo real")
    secao(uso, "login", "Login (supabase.auth)")
    funcoes(raiz, de_tipo(uso, "funcao"), uso)


def secao(uso, tipo, titulo):
    nomes = de_tipo(uso, tipo)
    print(f"\n## {titulo} ({len(nomes)})\n")
    for nome in nomes:
        print(f"- `{nome}`: {onde(uso[(tipo, nome)])}")
    if not nomes:
        print("Nenhum.")


def funcoes(raiz, chamadas, uso):
    fila, vistas = list(chamadas), {}
    while fila:
        nome = fila.pop()
        if nome not in vistas:
            vistas[nome] = edge(raiz, nome)
            fila += vistas[nome]["chama"]
    print(f"\n## Edge functions ({len(vistas)})\n")
    for nome, dado in sorted(vistas.items()):
        if not dado["existe"]:
            print(f"- `{nome}`: pasta não achada em `supabase/functions/`")
            continue
        destino = "**sai**: o NM 2.0 já faz pelo WhatsApp oficial e pelos agentes" if SAI.match(nome) else "vira Go"
        print(f"- `{nome}` ({dado['linhas']} linhas, {destino}); chamada em {onde(uso.get(('funcao', nome), [])) or 'outra edge function'}")
        for rotulo, chave in (("tabelas", "tabelas"), ("rpc", "rpc"), ("serviços externos", "externos"),
                              ("variáveis de ambiente", "env"), ("chama", "chama")):
            if dado[chave]:
                print(f"  - {rotulo}: {', '.join(f'`{v}`' for v in dado[chave])}")


def commit(raiz):
    saida = subprocess.run(["git", "-C", str(raiz), "log", "-1", "--format=%h de %cs"], capture_output=True, text=True)
    return f"NM ONE {saida.stdout.strip() or 'sem git'}"


def main():
    if len(sys.argv) < 2 or not (pathlib.Path(sys.argv[1]) / "src/App.tsx").is_file():
        sys.exit(__doc__)
    raiz = pathlib.Path(sys.argv[1]).resolve()
    if len(sys.argv) == 2:
        indice(raiz)
    else:
        inventario(raiz, sys.argv[2:])


if __name__ == "__main__":
    main()
