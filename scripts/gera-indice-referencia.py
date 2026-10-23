#!/usr/bin/env python3
"""Gera docs/referencia/<pasta>/INDICE.md: todo título de cada página, com arquivo:linha.

Uso: python3 -I scripts/gera-indice-referencia.py
O agente procura o tema no índice e lê só a seção apontada. Os scripts atualiza-referencia-* o chamam no fim.
"""
import pathlib
import re

RAIZ = pathlib.Path(__file__).resolve().parent.parent / "docs" / "referencia"
TITULO = re.compile(r"^(#{1,4})\s+(.+?)\s*#*$")
ANCORA = re.compile(r"\s*\{/\*.*?\*/\}")  # âncora do react.dev: {/*nome*/}


def titulos(arquivo: pathlib.Path) -> list[str]:
    linhas, em_codigo = [], False
    for numero, linha in enumerate(arquivo.read_text().splitlines(), 1):
        if linha.lstrip().startswith(("```", "~~~")):
            em_codigo = not em_codigo
            continue
        achado = None if em_codigo else TITULO.match(linha)
        if achado:
            recuo = "  " * (len(achado.group(1)) - 1)
            linhas.append(f"{recuo}- {ANCORA.sub("", achado.group(2))} — `{arquivo.relative_to(RAIZ)}:{numero}`")
    return linhas


def main() -> int:
    for pasta in sorted(p for p in RAIZ.iterdir() if p.is_dir()):
        partes = [f"# Índice de {pasta.name}\n",
                  "Gerado por `scripts/gera-indice-referencia.py`; não editar à mão. "
                  "Procure o tema aqui (`grep -i`) e leia só a linha apontada.\n"]
        for arquivo in sorted(pasta.rglob("*.md")):
            if arquivo.name in {"INDICE.md", "README.md"}:
                continue
            achados = titulos(arquivo)
            if achados:
                partes.append(f"\n## {arquivo.relative_to(pasta)}\n")
                partes.extend(achados)
        (pasta / "INDICE.md").write_text("\n".join(partes) + "\n")
        print(f"ok {pasta.name}/INDICE.md")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
