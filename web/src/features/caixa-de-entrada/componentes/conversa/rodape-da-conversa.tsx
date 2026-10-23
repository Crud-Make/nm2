import { cn } from "cn";

import type { ConversaResumo } from "@/api/tipos";

import { acaoDeAtendimento } from "../../regras/atendimento";

// sem campo de envio na parte A: o rodapé só diz quem está cuidando (o envio é outra feature)
function textoDoRodape(conversa: ConversaResumo, euId: string): string {
  if (conversa.atendimento === "ia") return "A IA está cuidando desta conversa.";
  if (conversa.atendimento === "aguardando_humano") {
    return `A IA pediu ajuda${conversa.motivo === undefined ? "" : `: ${conversa.motivo}`}.`;
  }
  const acao = acaoDeAtendimento(conversa, euId);
  return acao.tipo === "com-outro"
    ? `${acao.nome} assumiu esta conversa.`
    : "Você assumiu esta conversa.";
}

export function RodapeDaConversa({ conversa, euId }: { conversa: ConversaResumo; euId: string }) {
  const pedindoAjuda = conversa.atendimento === "aguardando_humano";
  return (
    <footer
      className={cn(
        "border-t px-5 py-3 text-center text-xs",
        pedindoAjuda
          ? "bg-atencao-fundo font-medium text-atencao"
          : "bg-painel text-muted-foreground",
      )}
    >
      {textoDoRodape(conversa, euId)}
    </footer>
  );
}
