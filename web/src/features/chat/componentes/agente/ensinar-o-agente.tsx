import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import { useConversaDoAgente } from "../../api/agente";
import { ConversaDoAgente } from "./conversa-do-agente";

// a mesma conversa do Agente da equipe, aberta na tela do Agente para ensinar o atendimento (spec 064)
// altura: na aba do /agente um bloco; no app do celular (/treinar) a tela toda
export function EnsinarOAgente({
  altura = "h-[70vh]",
  dica = true,
}: {
  altura?: string;
  dica?: boolean;
}) {
  const q = useConversaDoAgente();
  if (q.isPending) {
    return (
      <Carregando rotulo="Abrindo a conversa">
        <Esqueleto className="h-96 w-full" />
      </Carregando>
    );
  }
  if (q.isError) {
    return (
      <div role="alert" className="flex items-center gap-2 text-sm">
        <span className="text-destructive">
          Não foi possível abrir a conversa.
        </span>
        <Button
          variante="contorno"
          className="h-7 text-xs"
          onClick={() => void q.refetch()}
        >
          Tentar de novo
        </Button>
      </div>
    );
  }
  return (
    <div className={`flex ${altura} flex-col rounded-lg border`}>
      {dica && (
        <p className="border-b px-4 py-2 text-sm text-muted-foreground">
          Diga como o agente deve atender ("não fala assim", "a consulta custa
          X"). Ele mostra o que muda no manual e só grava quando você confirmar.
        </p>
      )}
      <ConversaDoAgente conversa={q.data} aoVoltar={() => {}} />
    </div>
  );
}
