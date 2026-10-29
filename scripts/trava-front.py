#!/usr/bin/env python3
"""Trava do front: toda chamada ao servidor sai pelo cliente tipado do contrato (decisões 005 e 001).

Uso (na pasta web/, depois de `pnpm gerar:api`):
  python3 -I ../scripts/trava-front.py src

Reprova:
  1. Rede fora do cliente: fetch, XMLHttpRequest, axios, EventSource (só o tempo-real pode), Supabase.
  2. Caminho de API escrito à mão que não existe no contrato gerado (src/api/esquema.d.ts).
Não cobre a fronteira entre features: isso é o `pnpm fronteira` (dependency-cruiser).
"""
import pathlib
import re
import sys

PERMITIDO_REDE = ("src/api/", "src/tempo-real/")  # o cliente e a conexão SSE única
# Dívida conhecida (005: um EventSource só, em src/tempo-real). Sai desta lista quando a conexão migrar.
DIVIDA_CONHECIDA = {"src/features/caixa-de-entrada/api/tempo-real.ts"}
REDE = re.compile(r"\bfetch\s*\(|\bXMLHttpRequest\b|\baxios\b|\bnew\s+EventSource\b|@supabase")
CHAMADA = re.compile(r"""cliente\s*\.\s*(GET|POST|PUT|PATCH|DELETE)\(\s*['"]([^'"]+)['"]""")
CAMINHO_DO_CONTRATO = re.compile(r'^\s*"(/[^"]+)":\s*\{', re.MULTILINE)


def arquivos(raiz):
    for arq in sorted(raiz.rglob("*")):
        if arq.suffix in (".ts", ".tsx") and not arq.name.endswith(".d.ts"):
            yield arq


def caminhos_do_contrato(raiz):
    esquema = raiz / "api" / "esquema.d.ts"
    if not esquema.exists():
        sys.exit("trava-front: src/api/esquema.d.ts não existe; rode `pnpm gerar:api` antes")
    return set(CAMINHO_DO_CONTRATO.findall(esquema.read_text(encoding="utf-8")))


def main():
    base = pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else "src")
    raiz = base.resolve()
    contrato = caminhos_do_contrato(raiz)
    problemas = []

    for arq in arquivos(raiz):
        rel = arq.relative_to(raiz.parent).as_posix()
        teste = arq.name.endswith((".test.ts", ".test.tsx"))
        if not rel.startswith(PERMITIDO_REDE) and not teste and rel not in DIVIDA_CONHECIDA:
            for n, linha in enumerate(arq.read_text(encoding="utf-8").splitlines(), 1):
                if REDE.search(linha):
                    problemas.append(f"{rel}:{n}: rede fora do cliente tipado: {linha.strip()}")
        for n, linha in enumerate(arq.read_text(encoding="utf-8").splitlines(), 1):
            for _, caminho in CHAMADA.findall(linha):
                if caminho not in contrato:
                    problemas.append(f"{rel}:{n}: caminho fora do contrato: {caminho}")

    if problemas:
        print("trava-front: reprovado")
        print("\n".join(problemas))
        sys.exit(1)
    print(f"trava-front: ok ({len(contrato)} caminhos no contrato)")


if __name__ == "__main__":
    main()
