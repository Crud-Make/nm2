import { useState } from "react";

import type { Canal } from "@/api/tipos";

import { sobraDoTexto } from "../../regras/limites";
import { BotaoDaCaixa } from "./botao-da-caixa";
import { IconeEnviar, IconeFechar } from "./icones";
import type { Previa } from "./use-arquivo-escolhido";

interface Props {
  canal: Canal;
  previa: Previa;
  // com legenda (mesmo vazia) envia; sem argumento, cancela
  aoFechar: (legenda?: string) => void;
}

// como no WhatsApp: a foto ou o vídeo ocupa a conversa, com a legenda embaixo e o enviar
export function PreviaDeMidia({ canal, previa, aoFechar }: Props) {
  const video = previa.arquivo.type.startsWith("video/");
  return (
    <div
      role="dialog"
      aria-label="Prévia do envio"
      className="absolute inset-0 z-30 flex flex-col bg-muted"
    >
      <div className="flex h-16 shrink-0 items-center gap-3 px-3">
        <BotaoDaCaixa rotulo="Cancelar envio" onClick={() => aoFechar()}>
          <IconeFechar />
        </BotaoDaCaixa>
        <p className="truncate text-sm font-medium text-foreground">
          {previa.arquivo.name}
        </p>
      </div>
      <div className="grid min-h-0 flex-1 place-items-center p-6">
        {video ? (
          <video
            controls
            src={previa.url}
            className="max-h-full max-w-full rounded-lg"
          />
        ) : (
          <img
            src={previa.url}
            alt="Prévia"
            className="max-h-full max-w-full rounded-lg object-contain"
          />
        )}
      </div>
      <Legenda canal={canal} aoEnviar={aoFechar} />
    </div>
  );
}

function Legenda({
  canal,
  aoEnviar,
}: {
  canal: Canal;
  aoEnviar: (legenda: string) => void;
}) {
  const [legenda, setLegenda] = useState("");
  const passou = sobraDoTexto(canal, legenda) < 0;
  return (
    <form
      className="mx-auto flex w-full max-w-190 items-center gap-2 px-4 pb-6"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (!passou) aoEnviar(legenda);
      }}
    >
      <input
        autoFocus
        value={legenda}
        onChange={(evento) => setLegenda(evento.target.value)}
        aria-label="Legenda"
        placeholder="Adicione uma legenda"
        className="h-11 flex-1 rounded-lg bg-card px-3 text-[15px] text-foreground outline-none placeholder:text-muted-foreground"
      />
      <BotaoDaCaixa
        type="submit"
        rotulo="Enviar"
        disabled={passou}
        className="size-12 bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground"
      >
        <IconeEnviar />
      </BotaoDaCaixa>
    </form>
  );
}
