#!/usr/bin/env python3
"""Baixa de novo a documentação do Postgres e do pgvector listada em docs/referencia/postgres/fontes.txt.

Uso: python3 -I scripts/atualiza-referencia-postgres.py
Cada linha de fontes.txt: <url> <arquivo de destino>. Página HTML vira texto (só o conteúdo); .md vem cru.
"""
import datetime
import html.parser
import pathlib
import subprocess
import sys
import urllib.request

RAIZ = pathlib.Path(__file__).resolve().parent.parent / "docs" / "referencia" / "postgres"
CONTEUDO = {"docContent", "content"}  # id do miolo em postgresql.org e na wiki
BLOCOS = {"p", "div", "pre", "li", "tr", "h1", "h2", "h3", "h4", "dt", "dd", "table", "br"}


class Texto(html.parser.HTMLParser):
    """Guarda só o texto do miolo da página, com quebra de linha nos blocos e cerquilha nos títulos."""

    def __init__(self) -> None:
        super().__init__()
        self.nivel = 0
        self.partes: list[str] = []

    def handle_starttag(self, tag: str, attrs: list) -> None:
        if self.nivel:
            self.nivel += tag not in {"br", "img", "hr", "meta", "link", "input"}
            if tag in BLOCOS:
                self.partes.append("\n")
            if tag in {"h1", "h2", "h3", "h4"}:
                self.partes.append("#" * int(tag[1]) + " ")
            if tag == "pre":
                self.partes.append("```\n")
        elif dict(attrs).get("id") in CONTEUDO:
            self.nivel = 1

    def handle_endtag(self, tag: str) -> None:
        if self.nivel and tag not in {"br", "img", "hr", "meta", "link", "input"}:
            if tag == "pre":
                self.partes.append("\n```")
            self.nivel -= 1

    def handle_data(self, dado: str) -> None:
        if self.nivel:
            self.partes.append(dado)


def baixar(url: str) -> str:
    pedido = urllib.request.Request(url, headers={"User-Agent": "nm2-referencia"})
    corpo = urllib.request.urlopen(pedido, timeout=30).read().decode("utf-8")
    if url.endswith(".md"):
        return corpo.strip()
    leitor = Texto()
    leitor.feed(corpo)
    linhas = (l.rstrip() for l in "".join(leitor.partes).splitlines())
    texto = "\n".join(l for i, l in enumerate(linhas) if l or i == 0)
    if not texto.strip():
        raise ValueError("página sem o miolo esperado")
    return texto.strip()


def main() -> int:
    hoje = datetime.date.today().strftime("%d/%m/%Y")
    falhas = 0
    for linha in (RAIZ / "fontes.txt").read_text().splitlines():
        if not linha.strip() or linha.startswith("#"):
            continue
        url, arquivo = linha.split()
        try:
            texto = baixar(url)
        except Exception as erro:  # uma página fora do ar não impede as outras
            print(f"falhou {url}: {erro}")
            falhas += 1
            continue
        cabecalho = (f"<!-- Fonte: {url} — baixado em {hoje}. Cópia da documentação oficial "
                     "para consulta; em dúvida, vale a original. -->")
        (RAIZ / arquivo).write_text(f"{cabecalho}\n\n{texto}\n")
        print(f"ok {arquivo}")
    return 1 if falhas else 0


if __name__ == "__main__":
    saida = main()
    subprocess.run([sys.executable, "-I", str(pathlib.Path(__file__).with_name("gera-indice-referencia.py"))], check=True)
    raise SystemExit(saida)
