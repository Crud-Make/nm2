import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import {
  useAceitarProposta,
  useRecusarProposta,
  type PropostaAgente,
} from "../../api/agente";
import { textoDoErro } from "../../formatacao";

function mensagemDoErro(erro: unknown): string {
  if (ehStatus(erro, 409)) return "Esta proposta já foi decidida ou expirou.";
  if (ehStatus(erro, 422) || ehStatus(erro, 403)) {
    return textoDoErro(erro, "Não foi possível fazer isto. Confira o pedido.");
  }
  return "Não foi possível concluir agora. Tente de novo.";
}

function desfecho(
  status: PropostaAgente["status"],
  texto: string | undefined,
): string {
  if (status === "aceita") return texto ?? "Feito";
  return status === "recusada" ? "Cancelada" : "Expirou";
}

// proposta fora de tarefa.criar (spec 063): só o resumo do que será feito, confirmar ou cancelar
export function CartaoDaAcao(p: {
  proposta: PropostaAgente;
  conversaId: string;
}) {
  const { proposta } = p;
  // o mutation fica aqui, acima do status: o texto do aceite só vem na resposta e some se o componente desmontar
  const aceitar = useAceitarProposta(proposta.id, p.conversaId);
  const recusar = useRecusarProposta(proposta.id, p.conversaId);
  const ocupado = aceitar.isPending || recusar.isPending;
  const erro = aceitar.error ?? recusar.error;
  return (
    <>
      <p className="text-xs break-words whitespace-pre-wrap">
        {proposta.resumo}
      </p>
      {proposta.status === "aberta" ? (
        <>
          {erro !== null && (
            <p role="alert" className="mt-2 text-xs text-destructive">
              {mensagemDoErro(erro)}
            </p>
          )}
          <div className="mt-2 flex gap-2">
            <Button
              className="h-8 text-xs"
              disabled={ocupado}
              onClick={() => aceitar.mutate({})}
            >
              {aceitar.isPending ? "Fazendo..." : "Confirmar"}
            </Button>
            <Button
              variante="contorno"
              className="h-8 text-xs"
              disabled={ocupado}
              onClick={() => recusar.mutate()}
            >
              Cancelar
            </Button>
          </div>
        </>
      ) : (
        <p className="mt-2 border-t pt-2 text-xs whitespace-pre-wrap text-muted-foreground">
          {desfecho(proposta.status, aceitar.data?.texto)}
        </p>
      )}
    </>
  );
}
