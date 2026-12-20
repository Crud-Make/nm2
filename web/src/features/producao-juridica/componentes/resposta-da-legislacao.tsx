import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import { textoDoMotivo, type RespostaLegislacao } from "../api/legislacao";
import { FontesOficiais } from "./fontes-oficiais";

type Artigo = RespostaLegislacao["artigos"][number];

export function RespostaDaLegislacao({ r }: { r: RespostaLegislacao }) {
  return (
    <section aria-label="Resultado da consulta" className="space-y-4">
      {r.resposta !== undefined && (
        <div className="space-y-2 rounded-lg border p-4">
          <p className="text-xs font-medium text-muted-foreground">
            {r.fontes !== undefined && r.fontes.length > 0
              ? "Resposta da IA, baseada nos artigos abaixo e nos sites oficiais"
              : "Resposta da IA, baseada só nos artigos abaixo"}
          </p>
          <p className="text-sm leading-relaxed whitespace-pre-wrap">{r.resposta}</p>
          <FontesOficiais fontes={r.fontes} />
        </div>
      )}
      {r.motivoIA !== undefined && (
        <p role="status" className="rounded-lg bg-atencao-fundo p-3 text-sm text-atencao">
          {textoDoMotivo(r.motivoIA)}
        </p>
      )}
      {r.artigos.length > 0 ? (
        <div className="space-y-2">
          <p className="text-xs font-medium text-muted-foreground">
            Artigos encontrados ({r.artigos.length})
          </p>
          {r.artigos.map((a, i) => (
            <CartaoDoArtigo key={`${a.norma}-${a.numero}-${i}`} artigo={a} />
          ))}
        </div>
      ) : (
        <div className="rounded-lg border">
          <EstadoVazio titulo="Nenhum artigo encontrado">
            Tente outras palavras, ou confira se a norma que você procura está entre as carregadas.
          </EstadoVazio>
        </div>
      )}
    </section>
  );
}

function CartaoDoArtigo({ artigo }: { artigo: Artigo }) {
  const [aberto, setAberto] = useState(false);
  const [copiado, setCopiado] = useState(false);
  const copiar = () => {
    void navigator.clipboard
      .writeText(`${artigo.norma} — ${artigo.numero}\n\n${artigo.texto}`)
      .then(() => {
        setCopiado(true);
        setTimeout(() => setCopiado(false), 2000);
      });
  };
  return (
    <div className="rounded-lg bg-muted/40">
      <div className="flex items-center gap-3 p-3">
        <button
          type="button"
          aria-expanded={aberto}
          onClick={() => setAberto((v) => !v)}
          className="flex min-w-0 flex-1 items-center gap-3 text-left"
        >
          <span className="shrink-0 text-sm font-medium">{artigo.numero}</span>
          <span className="shrink-0 rounded border px-1.5 text-[10px]">{artigo.norma}</span>
          {!aberto && (
            <span className="min-w-0 truncate text-xs text-muted-foreground">
              {artigo.texto.slice(0, 90)}
            </span>
          )}
        </button>
        <Button variante="contorno" className="h-7 shrink-0 px-2 text-xs" onClick={copiar}>
          {copiado ? "Copiado" : "Copiar"}
        </Button>
      </div>
      {aberto && (
        <p className="px-3 pb-3 text-sm leading-relaxed whitespace-pre-wrap">{artigo.texto}</p>
      )}
    </div>
  );
}
