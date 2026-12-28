#!/usr/bin/env python3
"""Envia uma base aprovada ao CACO pelo canal de conhecimento (spec 099) e confere a indexação.

Uso: scripts/envia-base-caco.py <chave-da-base> <arquivo.md> [--nome NOME] [--restrita-direcao]
     scripts/envia-base-caco.py --consulta "pergunta"
     scripts/envia-base-caco.py --lista

NM_URL é o endereço da API (ex.: https://nm.exemplo.com.br). A chave do canal NÃO é lida aqui: no ambiente do Claude o
proxy injeta o cabeçalho Authorization para esse host (segredo de rede, decisão 037). Fora dele, NM_CHAVE_CANAL.
"""
import argparse
import hashlib
import json
import os
import sys
import time
import urllib.error
import urllib.request


def chamar(metodo, caminho, corpo=None):
    raiz = os.environ["NM_URL"].rstrip("/")
    if not raiz.startswith(("https://", "http://localhost:", "http://127.0.0.1:")):
        sys.exit("NM_URL precisa ser https: a chave do canal vai no cabeçalho")
    url = raiz + "/v1/conhecimento/canal/servico" + caminho
    dados = json.dumps(corpo).encode() if corpo is not None else None
    req = urllib.request.Request(url, data=dados, method=metodo)
    req.add_header("Content-Type", "application/json")
    chave = os.environ.get("NM_CHAVE_CANAL")
    req.add_header("Authorization", "Bearer " + (chave or "nmcc_injetada-pelo-proxy"))
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            texto = r.read().decode()
            return r.status, json.loads(texto) if texto else None
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()[:300]
    except OSError as e:  # sem rede ou tempo esgotado
        return 0, str(e)


def enviar(chave, arquivo, nome, restrita):
    texto = open(arquivo, encoding="utf-8").read()
    soma = hashlib.sha256(texto.encode("utf-8")).hexdigest()
    corpo = {"nome": nome or chave, "texto": texto, "sha256": soma, "restritaDirecao": restrita}
    status, r = chamar("PUT", "/bases/" + chave, corpo)
    print(f"envio: {status} sha256={soma}", r if status != 200 else {k: r[k] for k in ("estado", "alterada")})
    if status != 200:
        sys.exit(1)
    for _ in range(40):  # até ~10 min pela indexação
        status, lista = chamar("GET", "/bases")
        itens = lista["itens"] if status == 200 else []  # falha passageira: tenta na próxima volta
        base = next((b for b in itens if b["chave"] == chave), None)
        if base and base["estado"] in ("pronta", "falha"):
            print(f"indexação: {base['estado']}, {base.get('trechos', 0)} trechos")
            sys.exit(0 if base["estado"] == "pronta" else 1)
        time.sleep(15)
    print("indexação: ainda em andamento depois de 10 min")
    sys.exit(1)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("chave", nargs="?")
    p.add_argument("arquivo", nargs="?")
    p.add_argument("--nome")
    p.add_argument("--restrita-direcao", action="store_true")
    p.add_argument("--consulta")
    p.add_argument("--lista", action="store_true")
    a = p.parse_args()
    if a.lista:
        print(json.dumps(chamar("GET", "/bases"), ensure_ascii=False, indent=1))
    elif a.consulta:
        status, r = chamar("POST", "/consulta", {"pergunta": a.consulta})
        print(status, json.dumps(r, ensure_ascii=False, indent=1)[:4000])
    elif a.chave and a.arquivo:
        enviar(a.chave, a.arquivo, a.nome, a.restrita_direcao)
    else:
        p.print_help()


if __name__ == "__main__":
    main()
