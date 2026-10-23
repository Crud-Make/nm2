#!/usr/bin/env python3
"""Baixa de novo os guias oficiais de Go listados em docs/referencia/go/fontes.txt.

Uso: python3 -I scripts/atualiza-referencia-go.py
Markdown é salvo como veio; HTML (Effective Go) vira texto com títulos e blocos de código.
"""
import datetime
import html.parser
import pathlib
import re
import subprocess
import sys
import urllib.request

RAIZ = pathlib.Path(__file__).resolve().parent.parent / "docs" / "referencia" / "go"


class ParaMarkdown(html.parser.HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.partes: list[str] = []
        self.em_pre = False

    def handle_starttag(self, tag, attrs):
        if tag in {"h1", "h2", "h3", "h4"}:
            self.partes.append("\n\n" + "#" * int(tag[1]) + " ")
        elif tag == "pre":
            self.em_pre = True
            self.partes.append("\n\n```go\n")
        elif tag in {"p", "li"} and not self.em_pre:
            self.partes.append("\n\n" if tag == "p" else "\n- ")

    def handle_endtag(self, tag):
        if tag == "pre":
            self.em_pre = False
            self.partes.append("\n```\n")

    def handle_data(self, data):
        self.partes.append(data if self.em_pre else re.sub(r"\s+", " ", data))


def baixar(url: str) -> str:
    pedido = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    resposta = urllib.request.urlopen(pedido, timeout=30)
    corpo = resposta.read().decode("utf-8")
    if "text/html" not in resposta.headers.get("Content-Type", ""):
        return corpo.strip()
    conversor = ParaMarkdown()
    conversor.feed(corpo)
    return "".join(conversor.partes).strip()


def main() -> int:
    hoje = datetime.date.today().strftime("%d/%m/%Y")
    falhas = 0
    for linha in (RAIZ / "fontes.txt").read_text().splitlines():
        if not linha.strip() or linha.startswith("#"):
            continue
        url, arquivo = linha.split()
        try:
            texto = baixar(url)
        except Exception as erro:  # uma fonte fora do ar não impede as outras
            print(f"falhou {url}: {erro}")
            falhas += 1
            continue
        cabecalho = f"<!-- Fonte: {url} — baixado em {hoje}. Cópia para consulta; em dúvida, vale a original. -->"
        (RAIZ / arquivo).write_text(f"{cabecalho}\n\n{texto}\n")
        print(f"ok {arquivo} ({len(texto)} chars)")
    return 1 if falhas else 0


if __name__ == "__main__":
    saida = main()
    subprocess.run([sys.executable, "-I", str(pathlib.Path(__file__).with_name("gera-indice-referencia.py"))], check=True)
    raise SystemExit(saida)
