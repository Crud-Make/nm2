import { cn } from "cn";

import { relogioDaJanela } from "../../regras/janela";
import { useAgora } from "./use-agora";

// janela de 24 h do WhatsApp: com 2 h ou menos o texto ganha a cor de atenção
export function RelogioDaJanela({
  janelaAbertaAte,
}: {
  janelaAbertaAte: string | undefined;
}) {
  const relogio = relogioDaJanela(janelaAbertaAte, useAgora());
  if (relogio === undefined) return null;
  return (
    <p
      className={cn(
        "px-2 pb-1 text-xs tabular-nums",
        relogio.emDestaque
          ? "font-medium text-atencao"
          : "text-muted-foreground",
      )}
    >
      {relogio.texto}
    </p>
  );
}
