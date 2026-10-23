#!/usr/bin/env python3
"""Baixa de novo a documentação da Meta listada em docs/referencia/meta/fontes.txt.

Uso: python3 -I scripts/atualiza-referencia-meta.py
Cada linha de fontes.txt: <caminho depois de /documentation/> <arquivo de destino>.
A Meta publica cada página também em Markdown (<url>.md), dentro de um <pre>; é dele que lemos.
"""
import datetime
import html
import pathlib
import re
import subprocess
import sys
import urllib.request

RAIZ = pathlib.Path(__file__).resolve().parent.parent / "docs" / "referencia" / "meta"
BASE = "https://developers.facebook.com/documentation/"


def baixar(caminho: str) -> str:
    pedido = urllib.request.Request(BASE + caminho + ".md", headers={"User-Agent": "Mozilla/5.0"})
    corpo = urllib.request.urlopen(pedido, timeout=30).read().decode("utf-8")
    achado = re.search(r"<pre[^>]*>(.*)</pre>", corpo, re.S)
    if not achado:
        raise ValueError("página sem o bloco <pre> de Markdown")
    return html.unescape(achado.group(1)).strip()


def main() -> int:
    hoje = datetime.date.today().strftime("%d/%m/%Y")
    falhas = 0
    for linha in (RAIZ / "fontes.txt").read_text().splitlines():
        if not linha.strip() or linha.startswith("#"):
            continue
        caminho, arquivo = linha.split()
        try:
            texto = baixar(caminho)
        except Exception as erro:  # uma página fora do ar não impede as outras
            print(f"falhou {caminho}: {erro}")
            falhas += 1
            continue
        cabecalho = (f"<!-- Fonte: {BASE}{caminho} — baixado em {hoje}. Cópia da documentação oficial "
                     "da Meta para consulta; em dúvida, vale a página original. -->")
        (RAIZ / arquivo).write_text(f"{cabecalho}\n\n{texto}\n")
        print(f"ok {arquivo}")
    return 1 if falhas else 0


if __name__ == "__main__":
    saida = main()
    subprocess.run([sys.executable, "-I", str(pathlib.Path(__file__).with_name("gera-indice-referencia.py"))], check=True)
    raise SystemExit(saida)
