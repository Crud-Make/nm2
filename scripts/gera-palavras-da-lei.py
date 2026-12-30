#!/usr/bin/env python3
"""Gera api/internal/minutas/palavras_da_lei.txt: o que a norma federal escreve em minúscula e não é nome de gente.

Uso: python3 -I scripts/gera-palavras-da-lei.py   (baixa uns 20 MB, leva cerca de 1 minuto)
Linha de uma palavra ("reclusao"): está na norma em minúscula e quase ninguém se chama assim.
Linha de duas ("plano saude"): expressão da norma com palavra que também é nome, no singular e sem a ligação do meio.
Textos: acervo ctresb/leis, o mesmo do serviço de leis (decisão 032). Nomes e sobrenomes: IBGE, Nomes no Brasil,
Censo 2022 (https://censo2022.ibge.gov.br/nomes/).
"""
import collections
import concurrent.futures
import json
import math
import pathlib
import re
import time
import unicodedata
import urllib.request

DESTINO = pathlib.Path(__file__).resolve().parent.parent / "api/internal/minutas/palavras_da_lei.txt"
ACERVO = "https://raw.githubusercontent.com/ctresb/leis/fffa1c0ef82f709c83c0bf8e10c1854fb73f73a9/"
CENSO = "https://servicodados.ibge.gov.br/api/v3/nomes/2022/localidade/0/ranking/{}?page={}"

GENTE = 100  # pessoas no país com o nome ou sobrenome: daí para cima, a palavra sozinha é tratada como nome
RARO = 5000  # expressão de dois nomes só entra se os dois são raros: "décimo terceiro" sim, "luz baixa" não
VEZES = 3  # menos que isso, a palavra pode ser erro do texto
ASSOCIACAO = 3  # bits acima do acaso (8 vezes) para o par ser expressão: "guarda compartilhada" tem 10, "nome social" 3,7
AGNOMES = "filho filha neto neta junior sobrinho sobrinha segundo".split()  # vêm no nome e o Censo não os conta
# As ligacoes de tema_palavras.go: o Go as pula ao juntar as vizinhas.
LIGACOES = set("""a as o os e de da do das dos em no na nos nas para pra pro por pela pelo com sem sobre ao aos um uma que qual
quais como contra entre""".split())

# As normas que o serviço de leis conhece pelo apelido e as que dão nome aos assuntos do escritório: previdência, trabalho,
# saúde, família, imposto, registro, consumo, marca e empresa.
NORMAS = """constituicao
del-911-1969-10-01 del-2848-1940-12-07 del-3689-1941-10-03 del-5452-1943-05-01 dec-8727-2016-04-28 dec-10854-2021-11-10
lcp-101-2000-05-04 lcp-123-2006-12-14 lcp-141-2012-01-13 lcp-142-2013-05-08 lcp-150-2015-06-01 lei-605-1949-01-05
lei-4090-1962-07-13 lei-4591-1964-12-16 lei-4737-1965-07-15 lei-5172-1966-10-25 lei-5478-1968-07-25 lei-6015-1973-12-31
lei-6404-1976-12-15 lei-6515-1977-12-26 lei-6830-1980-09-22 lei-7210-1984-07-11 lei-7347-1985-07-24 lei-7357-1985-09-02
lei-7418-1985-12-16 lei-7565-1986-12-19 lei-7713-1988-12-22 lei-7783-1989-06-28 lei-7998-1990-01-11 lei-8009-1990-03-29
lei-8036-1990-05-11 lei-8069-1990-07-13 lei-8078-1990-09-11 lei-8080-1990-09-19 lei-8112-1990-12-11 lei-8142-1990-12-28
lei-8212-1991-07-24 lei-8213-1991-07-24 lei-8245-1991-10-18 lei-8429-1992-06-02 lei-8742-1993-12-07 lei-8906-1994-07-04
lei-8987-1995-02-13 lei-9099-1995-09-26 lei-9249-1995-12-26 lei-9250-1995-12-26 lei-9279-1996-05-14 lei-9307-1996-09-23
lei-9503-1997-09-23 lei-9514-1997-11-20 lei-9610-1998-02-19 lei-9656-1998-06-03 lei-9784-1999-01-29 lei-9961-2000-01-28
lei-10257-2001-07-10 lei-10259-2001-07-12 lei-10406-2002-01-10 lei-10741-2003-10-01 lei-10779-2003-11-25
lei-10820-2003-12-17 lei-10826-2003-12-22 lei-11101-2005-02-09 lei-11340-2006-08-07 lei-11343-2006-08-23
lei-11770-2008-09-09 lei-11788-2008-09-25 lei-12016-2009-08-07 lei-12318-2010-08-26 lei-12506-2011-10-11
lei-12527-2011-11-18 lei-12651-2012-05-25 lei-12965-2014-04-23 lei-13105-2015-03-16 lei-13140-2015-06-26
lei-13146-2015-07-06 lei-13709-2018-08-14 lei-14133-2021-04-01""".split()
PASTAS = {"dec": "decretos", "del": "decretos-lei", "lcp": "leis-complementares", "lei": "leis-ordinarias"}


def baixar(url: str) -> str:
    pedido = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    for tentativa in range(4):
        try:
            with urllib.request.urlopen(pedido, timeout=60) as r:
                return r.read().decode("utf-8")
        except OSError:
            if tentativa == 3:
                raise
            time.sleep(2**tentativa)
    raise AssertionError("inalcançável")


def endereco(norma: str) -> str:
    if norma == "constituicao":
        return ACERVO + "constituicao.md"
    tipo, _, ano = norma.split("-")[:3]
    return f"{ACERVO}federal/{PASTAS[tipo]}/{ano}/{norma}.md"


def normas() -> list[str]:
    """Texto das normas, sem o cabeçalho, os links e as marcas do Markdown."""
    with concurrent.futures.ThreadPoolExecutor(8) as fila:
        textos = list(fila.map(baixar, map(endereco, NORMAS)))
    return [re.sub(r"\]\([^)]*\)|https?://\S+|[*_`\\]", " ", t.split("\n---\n", 1)[-1]) for t in textos]


def censo(minimo: int) -> collections.Counter[str]:
    """Quantas pessoas têm cada nome ou sobrenome, dos que ao menos `minimo` pessoas têm (a lista vem da maior para a menor)."""
    gente: collections.Counter[str] = collections.Counter()
    with concurrent.futures.ThreadPoolExecutor(10) as fila:
        for lista in ("nome", "sobrenome"):
            pagina, menor = 1, minimo
            while menor >= minimo:
                for corpo in fila.map(baixar, [CENSO.format(lista, p) for p in range(pagina, pagina + 50)]):
                    for item in json.loads(corpo)["items"]:
                        menor = item["frequencia"]
                        if menor >= minimo:
                            gente[base(item["nome"])] += menor
                pagina += 50
    return gente


def base(palavra: str) -> str:
    """A palavra como o Go a compara (semAcento em tema_palavras.go): minúscula e sem acento."""
    return "".join(c for c in unicodedata.normalize("NFD", palavra.lower()) if not unicodedata.combining(c))


def singular(palavra: str) -> str:
    """O singular como o Go o faz (semPlural em tema_palavras.go)."""
    return palavra.removesuffix("s")


def vizinhas(texto: str) -> list[list[str]]:
    """As palavras em minúscula que a norma escreve lado a lado: só espaço, hífen e ligação no meio, como o junto do Go."""
    grupos: list[list[str]] = [[]]
    for trecho in re.split(r"[^\w\s-]|[\d\n]", texto):
        grupos.append([])
        for palavra in re.findall(r"[^\W\d_]+", trecho):
            if palavra != palavra.lower():
                grupos.append([])
            elif base(palavra) not in LIGACOES:
                grupos[-1].append(base(palavra))
    return grupos


def main() -> None:
    gente = censo(GENTE)
    gente.update(dict.fromkeys(AGNOMES, RARO))
    vezes: collections.Counter[str] = collections.Counter()
    pares: collections.Counter[tuple[str, str]] = collections.Counter()
    com_nome = {}
    for grupo in (g for texto in normas() for g in vizinhas(texto)):
        vezes.update(grupo)
        for a, b in zip(grupo, grupo[1:]):
            par = singular(a), singular(b)
            pares[par] += 1
            gentes = max(gente[a], gente[par[0]]), max(gente[b], gente[par[1]])
            if any(gentes):
                com_nome[par] = tuple(map(max, gentes, com_nome.get(par, (0, 0))))
    palavras = {p for p, n in vezes.items() if n >= VEZES and len(p) > 2}
    palavras |= {singular(p) for p in palavras if len(p) > 4}
    singulares: collections.Counter[str] = collections.Counter()
    for p, n in vezes.items():
        singulares[singular(p)] += n
    total = singulares.total()
    expressoes = {f"{a} {b}" for (a, b), gentes in com_nome.items() if pares[a, b] >= VEZES and min(len(a), len(b)) > 2
                  and (min(gentes) == 0 or max(gentes) < RARO)
                  and math.log2(pares[a, b] * total / (singulares[a] * singulares[b])) >= ASSOCIACAO}
    palavras -= gente.keys()
    DESTINO.write_text("\n".join(sorted(palavras | expressoes)) + "\n")
    print(f"{len(palavras)} palavras e {len(expressoes)} expressões de {len(NORMAS)} normas; {len(gente)} nomes do Censo de fora")


if __name__ == "__main__":
    main()
