#!/usr/bin/env python3
"""Gera as listas de api/internal/minutas que separam o assunto do nome de gente (spec 115, item 7).

Uso: python3 -I scripts/gera-palavras-da-lei.py   (baixa uns 25 MB em cerca de 1 minuto; precisa do pdftotext, do poppler)
palavras_da_lei.txt, linha de uma palavra ("reclusao"): os textos a escrevem em minúscula e quase ninguém se chama assim.
Linha de duas ("plano saude"): expressão dos textos com palavra que também é nome, no singular e sem a ligação do meio.
nomes_da_lei.txt: as palavras dos textos que são nome ou sobrenome de mais gente ("cota", "urbano"); só vale para a lista fechada.
Textos: acervo ctresb/leis, o mesmo do serviço de leis (decisão 032); temas repetitivos do STJ, dos dados abertos do tribunal
(CC-BY); livro de súmulas e orientações do TST. Nomes e sobrenomes: IBGE, Nomes no Brasil, Censo 2022
(https://censo2022.ibge.gov.br/nomes/). Fora, porque recusam consulta automática em 29/12/2026: STF, SCON do STJ e TNU.
"""
import collections
import concurrent.futures
import csv
import io
import json
import math
import pathlib
import re
import subprocess
import time
import unicodedata
import urllib.request

DESTINO = pathlib.Path(__file__).resolve().parent.parent / "api/internal/minutas"
ACERVO = "https://raw.githubusercontent.com/ctresb/leis/fffa1c0ef82f709c83c0bf8e10c1854fb73f73a9/"
TEMAS_STJ = ("https://dadosabertos.web.stj.jus.br/dataset/4238da2f-c07b-4c1a-b345-4402accacdcf"
             "/resource/df29da13-7d6b-41ba-ad96-cd1a5bbd191c/download/temas.csv")
LIVRO_TST = "https://www.tst.jus.br/documents/10157/63003/LivroInternet.pdf"
CENSO = "https://servicodados.ibge.gov.br/api/v3/nomes/2022/localidade/0/ranking/{}?page={}"

GENTE = 100  # pessoas no país com o nome ou sobrenome: daí para cima, a palavra sozinha é tratada como nome
RARO = 60000  # expressão de dois nomes só entra abaixo disso: "bem de família" e "banco de horas" sim, "luz baixa" não
FECHADA = 104  # a palavra da lista fechada (comuns) vira sobrenome daqui para cima: "prazo" tem 101 pessoas e "auxílio" 103
VEZES = 2  # menos que isso, no singular e no plural juntos, a palavra pode ser erro do texto
VEZES_PAR = 3  # e o par, vizinhança por acaso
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


def baixar(url: str) -> bytes:
    pedido = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    for tentativa in range(4):
        try:
            with urllib.request.urlopen(pedido, timeout=60) as r:
                return r.read()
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
    return [re.sub(r"\]\([^)]*\)|https?://\S+|[*_`\\]", " ", t.decode().split("\n---\n", 1)[-1]) for t in textos]


def precedentes() -> list[str]:
    """Os temas do STJ (a questão, a tese, o tema do STF ligado e o assunto da tabela do CNJ) e o livro do TST, em parágrafos."""
    csv.field_size_limit(10**7)
    temas = []
    for tema in csv.DictReader(io.StringIO(baixar(TEMAS_STJ).decode("utf-8-sig"))):
        temas += [tema[c] for c in ("questaoSubmetidaAJulgamento", "teseFirmada", "delimitacaoJulgado", "descricaoRepercussaoGeral")]
        temas.append(tema["Assuntos"].lower())  # nome de assunto: a tabela o escreve com maiúscula
    livro = subprocess.run(["pdftotext", "-", "-"], input=baixar(LIVRO_TST), capture_output=True, check=True).stdout.decode()
    livro = re.sub(r"-\n\s*", "", livro)  # a palavra cortada no fim da linha
    return ["\n".join(temas), re.sub(r"(?<!\n)\n(?!\s*\n)", " ", livro)]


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
                if palavra.isupper() and grupos[-1]:  # "multa do FGTS": a sigla fecha a expressão
                    grupos[-1].append(base(palavra))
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
    for grupo in (g for texto in normas() + precedentes() for g in vizinhas(texto)):
        vezes.update(grupo)
        for a, b in zip(grupo, grupo[1:]):
            par = singular(a), singular(b)
            pares[par] += 1
            gentes = max(gente[a], gente[par[0]]), max(gente[b], gente[par[1]])
            if any(gentes):
                com_nome[par] = tuple(map(max, gentes, com_nome.get(par, (0, 0))))
    singulares: collections.Counter[str] = collections.Counter()
    for p, n in vezes.items():
        singulares[singular(p)] += n
    palavras = {p for p in vezes if singulares[singular(p)] >= VEZES and len(p) > 2}
    palavras |= {singular(p) for p in palavras if len(p) > 4}
    total = singulares.total()
    expressoes = {f"{a} {b}" for (a, b), gentes in com_nome.items() if pares[a, b] >= VEZES_PAR and min(len(a), len(b)) > 1
                  and (min(gentes) == 0 or max(gentes) < RARO)
                  and math.log2(pares[a, b] * total / (singulares[a] * singulares[b])) >= ASSOCIACAO}
    palavras -= gente.keys()
    nomes = {p for p in vezes if gente[p] >= FECHADA and len(p) > 2}
    for arquivo, linhas in (("palavras_da_lei.txt", palavras | expressoes), ("nomes_da_lei.txt", nomes)):
        (DESTINO / arquivo).write_text("\n".join(sorted(linhas)) + "\n")
    print(f"{len(palavras)} palavras, {len(expressoes)} expressões e {len(nomes)} nomes de {len(NORMAS)} normas e 2 livros de precedentes")


if __name__ == "__main__":
    main()
