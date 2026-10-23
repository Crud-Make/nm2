#!/usr/bin/env python3
"""Baixa de novo a documentação do front listada em docs/referencia/front/fontes.txt.

Uso: python3 -I scripts/atualiza-referencia-front.py
Cada linha de fontes.txt: <dono/repo>@<branch>:<caminho> <arquivo de destino>.
Lê o Markdown oficial direto do repositório de cada projeto no GitHub.
"""
import datetime
import pathlib
import subprocess
import sys
import urllib.request

RAIZ = pathlib.Path(__file__).resolve().parent.parent / "docs" / "referencia" / "front"


def baixar(fonte: str) -> tuple[str, str]:
    repo, resto = fonte.split("@", 1)
    branch, caminho = resto.split(":", 1)
    url = f"https://raw.githubusercontent.com/{repo}/{branch}/{caminho}"
    pedido = urllib.request.Request(url, headers={"User-Agent": "nm2-referencia"})
    return url, urllib.request.urlopen(pedido, timeout=30).read().decode("utf-8").strip()


def main() -> int:
    hoje = datetime.date.today().strftime("%d/%m/%Y")
    falhas = 0
    for linha in (RAIZ / "fontes.txt").read_text().splitlines():
        if not linha.strip() or linha.startswith("#"):
            continue
        fonte, arquivo = linha.rsplit(" ", 1)
        try:
            url, texto = baixar(fonte)
        except Exception as erro:  # uma página fora do ar não impede as outras
            print(f"falhou {fonte}: {erro}")
            falhas += 1
            continue
        destino = RAIZ / arquivo
        destino.parent.mkdir(parents=True, exist_ok=True)
        cabecalho = (f"<!-- Fonte: {url} — baixado em {hoje}. Cópia da documentação oficial "
                     "para consulta; em dúvida, vale a original e os tipos em web/node_modules. -->")
        destino.write_text(f"{cabecalho}\n\n{texto}\n")
        print(f"ok {arquivo}")
    return 1 if falhas else 0


if __name__ == "__main__":
    saida = main()
    subprocess.run([sys.executable, "-I", str(pathlib.Path(__file__).with_name("gera-indice-referencia.py"))], check=True)
    raise SystemExit(saida)
