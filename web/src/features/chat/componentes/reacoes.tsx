import { useState } from "react";

import { Button } from "@/ui/button";

import type { MensagemChat } from "../api/mensagens";
import { EMOJIS, useReagir, type Emoji } from "../api/reacoes";
import { textoDoErro } from "../formatacao";
import { IconeChat } from "./icones";

// a mesma reação de novo tira (spec 041, item 14)
function useAlternar(m: MensagemChat, euId: string) {
  const reagir = useReagir(m.conversaId);
  const minha = (emoji: Emoji) =>
    (m.reacoes ?? []).some(
      (r) => r.emoji === emoji && r.usuarioIds.includes(euId),
    );
  const alternar = (emoji: Emoji) =>
    reagir.mutate({ mensagemId: m.id, emoji, tirar: minha(emoji) });
  return { reagir, minha, alternar };
}

function ErroDeReacao({ erro }: { erro: Error | null }) {
  if (erro === null) return null;
  return (
    <p role="alert" className="text-xs text-destructive">
      {textoDoErro(erro, "Não foi possível reagir. Tente de novo.")}
    </p>
  );
}

export function Reacoes(p: {
  m: MensagemChat;
  euId: string;
  nomeDe: (id: string) => string;
}) {
  const { reagir, minha, alternar } = useAlternar(p.m, p.euId);
  const lista = p.m.reacoes ?? [];
  if (lista.length === 0 && !reagir.isError) return null;
  return (
    <div className="mt-1 flex flex-wrap gap-1">
      {lista.map((r) => (
        <button
          key={r.emoji}
          type="button"
          aria-pressed={minha(r.emoji)}
          title={r.usuarioIds.map(p.nomeDe).join(", ")}
          disabled={reagir.isPending}
          onClick={() => alternar(r.emoji)}
          className="flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-xs aria-pressed:border-primary" // unslop-ignore: contador de reação é pílula, como no NM ONE (MensagemBubble.tsx)
        >
          <span>{r.emoji}</span>
          <span className="text-[10px] text-muted-foreground tabular-nums">
            {r.usuarioIds.length}
          </span>
        </button>
      ))}
      <ErroDeReacao erro={reagir.error} />
    </div>
  );
}

function OpcaoDeEmoji(p: {
  emoji: Emoji;
  minha: boolean;
  ocupado: boolean;
  aoEscolher: () => void;
}) {
  return (
    <button
      type="button"
      aria-label={`Reagir com ${p.emoji}`}
      aria-pressed={p.minha}
      disabled={p.ocupado}
      className="rounded p-1 text-base hover:bg-pairar"
      onClick={p.aoEscolher}
    >
      {p.emoji}
    </button>
  );
}

// compacta: só o ícone, para a barra que aparece no hover da mensagem da pasta (spec 074)
export function EscolherReacao(p: {
  m: MensagemChat;
  euId: string;
  compacta?: boolean;
}) {
  const { reagir, minha, alternar } = useAlternar(p.m, p.euId);
  const [aberto, setAberto] = useState(false);
  return (
    <div className="relative">
      {p.compacta ? (
        <button
          type="button"
          aria-label="Reagir"
          title="Reagir"
          aria-expanded={aberto}
          onClick={() => setAberto((a) => !a)}
          className="grid size-7 place-items-center rounded-md hover:bg-pairar hover:text-foreground"
        >
          <IconeChat nome="sorriso" classe="size-3.5" />
        </button>
      ) : (
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          aria-expanded={aberto}
          onClick={() => setAberto((a) => !a)}
        >
          Reagir
        </Button>
      )}
      {aberto && (
        <div
          role="group"
          aria-label="Reações"
          className={`absolute bottom-full z-10 mb-1 flex gap-0.5 rounded-lg border bg-card p-1 shadow-flutuante ${p.compacta ? "right-0" : ""}`}
        >
          {EMOJIS.map((emoji) => (
            <OpcaoDeEmoji
              key={emoji}
              emoji={emoji}
              minha={minha(emoji)}
              ocupado={reagir.isPending}
              aoEscolher={() => {
                alternar(emoji);
                setAberto(false);
              }}
            />
          ))}
        </div>
      )}
      <ErroDeReacao erro={reagir.error} />
    </div>
  );
}
