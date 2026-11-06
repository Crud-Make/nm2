import { useState } from "react";

import { Button } from "@/ui/button";

import type { Comentario } from "../../api/atividade";
import { EMOJIS, useReagirComentario, type Emoji } from "../../api/comentarios";
import { falha } from "./formato";

interface Props {
  c: Comentario;
  euId: string;
  nomeDe: (id: string) => string;
}

function EscolherEmoji(p: {
  minha: (e: Emoji) => boolean;
  ocupado: boolean;
  aoEscolher: (e: Emoji) => void;
}) {
  const [aberto, setAberto] = useState(false);
  return (
    <div className="relative">
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
      >
        Reagir
      </Button>
      {aberto && (
        <div
          role="group"
          aria-label="Reações"
          className="absolute bottom-full z-10 mb-1 flex gap-0.5 rounded-lg border bg-card p-1 shadow-flutuante"
        >
          {EMOJIS.map((emoji) => (
            <button
              key={emoji}
              type="button"
              aria-label={`Reagir com ${emoji}`}
              aria-pressed={p.minha(emoji)}
              disabled={p.ocupado}
              className="rounded p-1 text-base hover:bg-pairar"
              onClick={() => (p.aoEscolher(emoji), setAberto(false))}
            >
              {emoji}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

// a mesma reação de novo tira, como no chat (spec 055, item 15)
export function ReacoesDoComentario({ c, euId, nomeDe }: Props) {
  const reagir = useReagirComentario(c.tarefaId);
  const minha = (emoji: Emoji) =>
    c.reacoes.some((r) => r.emoji === emoji && r.usuarioIds.includes(euId));
  const alternar = (emoji: Emoji) => reagir.mutate({ id: c.id, emoji, tirar: minha(emoji) });
  return (
    <div className="flex flex-wrap items-center gap-1">
      {c.reacoes.map((r) => (
        <button
          key={r.emoji}
          type="button"
          aria-pressed={minha(r.emoji)}
          title={r.usuarioIds.map(nomeDe).join(", ")}
          disabled={reagir.isPending}
          onClick={() => alternar(r.emoji)}
          className="flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-xs aria-pressed:border-primary" // unslop-ignore: contador de reação é pílula, como no chat
        >
          <span>{r.emoji}</span>
          <span className="text-[10px] text-muted-foreground tabular-nums">
            {r.usuarioIds.length}
          </span>
        </button>
      ))}
      <EscolherEmoji minha={minha} ocupado={reagir.isPending} aoEscolher={alternar} />
      {reagir.isError && (
        <p role="alert" className="text-xs text-destructive">
          {falha(reagir.error, "Não foi possível reagir. Tente de novo.")}
        </p>
      )}
    </div>
  );
}
