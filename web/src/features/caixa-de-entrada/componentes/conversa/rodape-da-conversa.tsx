import { cn } from "cn";

import type { ConversaResumo } from "@/api/tipos";

import { acaoDeAtendimento } from "../../regras/atendimento";

// sem campo de envio na parte A: o rodapé só diz quem está cuidando (o envio é outra feature)
function textoDoRodape(conversa: ConversaResumo, euId: string): string {
  if (conversa.atendimento === "ia") return "Atendimento automático cuidando desta conversa";
  if (conversa.atendimento === "aguardando_humano") {
    return conversa.motivo === undefined
      ? "Precisa de você"
      : `Precisa de você: ${conversa.motivo}`;
  }
  const acao = acaoDeAtendimento(conversa, euId);
  return acao.tipo === "com-outro"
    ? `${acao.nome} assumiu esta conversa`
    : "Você assumiu esta conversa";
}

export function RodapeDaConversa({ conversa, euId }: { conversa: ConversaResumo; euId: string }) {
  const pedindoAjuda = conversa.atendimento === "aguardando_humano";
  return (
    <footer
      className={cn(
        "grid min-h-11 shrink-0 place-items-center border-t px-5 py-2 text-center text-xs",
        pedindoAjuda
          ? "bg-atencao-fundo font-medium text-atencao"
          : "bg-card text-muted-foreground",
      )}
    >
      {textoDoRodape(conversa, euId)}
    </footer>
  );
}
