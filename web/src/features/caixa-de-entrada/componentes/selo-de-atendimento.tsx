import { cn } from "cn";

import type { ConversaResumo } from "@/api/tipos";

import { quemCuida } from "../regras/atendimento";

const estilos: Record<ConversaResumo["atendimento"], string> = {
  ia: "bg-muted text-texto-2",
  aguardando_humano: "bg-atencao-fundo text-atencao",
  humano: "bg-canal-acento-suave text-canal-acento-texto",
};

export function SeloDeAtendimento({
  conversa,
  euId,
}: {
  conversa: ConversaResumo;
  euId: string;
}) {
  const quem = quemCuida(conversa, euId);
  if (quem === undefined) return null;
  return (
    <span
      className={cn(
        "inline-block h-[18px] max-w-28 shrink-0 truncate rounded px-1 text-[11px] leading-[18px] font-medium",
        estilos[conversa.atendimento],
      )}
    >
      <span className="sr-only">Quem cuida: </span>
      {quem}
    </span>
  );
}
