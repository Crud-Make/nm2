import { useRef } from "react";

import { Button } from "@/ui/button";

import { ACEITOS } from "./ler-anexo";
import type { Anexo, Conversa } from "./use-conversa";

export function Escrita({ c }: { c: Conversa }) {
  return (
    <div className="space-y-2 border-t p-3">
      {c.anexo !== null && <ChipDoAnexo anexo={c.anexo} aoTirar={() => c.setAnexo(null)} />}
      <div className="flex items-end gap-2">
        <BotaoDeAnexar lendo={c.lendo} aoEscolher={(f) => void c.anexar(f)} />
        <textarea
          aria-label="Pergunta"
          value={c.entrada}
          onChange={(e) => c.setEntrada(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey) {
              e.preventDefault();
              void c.enviar();
            }
          }}
          placeholder="Pergunte alguma coisa, ou anexe um documento…"
          rows={1}
          className="max-h-32 min-h-9 flex-1 resize-none rounded-md border bg-background px-3 py-2 text-sm"
        />
        <Button className="h-9 shrink-0" disabled={c.pensando} onClick={() => void c.enviar()}>
          Enviar
        </Button>
      </div>
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <p>Não cita jurisprudência. Confira sempre artigo citado de memória.</p>
        {c.mensagens.length > 0 && (
          <button type="button" onClick={c.limpar} className="hover:text-foreground">
            Limpar conversa
          </button>
        )}
      </div>
    </div>
  );
}

function ChipDoAnexo({ anexo, aoTirar }: { anexo: Anexo; aoTirar: () => void }) {
  return (
    <div className="flex items-center gap-2 rounded-md bg-muted px-2.5 py-2 text-xs">
      <span className="min-w-0 flex-1 truncate">{anexo.nome}</span>
      <span className="text-muted-foreground tabular-nums">
        {anexo.texto.length.toLocaleString("pt-BR")} car.
      </span>
      <button
        type="button"
        aria-label="Tirar anexo"
        onClick={aoTirar}
        className="text-muted-foreground hover:text-foreground"
      >
        ×
      </button>
    </div>
  );
}

function BotaoDeAnexar({ lendo, aoEscolher }: { lendo: boolean; aoEscolher: (f: File) => void }) {
  const arquivo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={arquivo}
        type="file"
        accept={ACEITOS}
        aria-label="Arquivo do anexo"
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0];
          if (f) aoEscolher(f);
          e.target.value = "";
        }}
      />
      <Button
        variante="contorno"
        className="h-9 shrink-0"
        disabled={lendo}
        onClick={() => arquivo.current?.click()}
      >
        {lendo ? "Lendo…" : "Anexar"}
      </Button>
    </>
  );
}
