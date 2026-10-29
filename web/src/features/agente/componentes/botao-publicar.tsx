import { useId } from "react";

import { Button } from "@/ui/button";

import { chaveDoAgente, usePublicar, type Agente } from "../api/agentes";
import { mensagemDoErro } from "../formatacao";

// o servidor diz o primeiro motivo que impede (spec 018, cenário 29) e confere de novo ao publicar (409)
function motivoDoBloqueio(agente: Agente, alterado: boolean): string | undefined {
  if (alterado) return "Salve o rascunho antes de publicar.";
  return agente.bloqueioPublicar;
}

export function BotaoPublicar({ agente, alterado }: { agente: Agente; alterado: boolean }) {
  const id = useId();
  const publicar = usePublicar(chaveDoAgente(agente));
  const bloqueio = motivoDoBloqueio(agente, alterado);
  const numero = agente.rascunho?.numero;

  return (
    <div className="space-y-1">
      <Button
        // desligado sem o azul: o botão de destaque não pode parecer clicável (claro e escuro)
        className="disabled:bg-muted disabled:text-muted-foreground disabled:opacity-100"
        disabled={bloqueio !== undefined || publicar.isPending}
        aria-describedby={id}
        onClick={() => publicar.mutate()}
      >
        {publicar.isPending
          ? "Publicando…"
          : numero !== undefined
            ? `Publicar versão ${numero}`
            : "Publicar"}
      </Button>
      {publicar.isError ? (
        <p id={id} role="alert" className="text-xs text-destructive">
          {mensagemDoErro(publicar.error, { padrao: "Não foi possível publicar. Tente de novo." })}
        </p>
      ) : (
        <p id={id} className="text-xs text-muted-foreground">
          {bloqueio ?? "Passa a atender a partir da próxima mensagem do cliente."}
        </p>
      )}
    </div>
  );
}
