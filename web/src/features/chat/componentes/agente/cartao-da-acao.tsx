import { ErroDaApi, ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import {
  useAceitarProposta,
  useRecusarProposta,
  type PropostaAgente,
} from "../../api/agente";
import { textoDoErro } from "../../formatacao";
import { ehDeNivel, lerAcaoDeNivel } from "./acao-de-nivel";

export function mensagemDoErro(erro: unknown, deNivel = false): string {
  if (ehStatus(erro, 409)) {
    if (erro instanceof ErroDaApi && erro.titulo === "Caco suspenso")
      return "Caco suspenso pela administração";
    // o back devolve o mesmo título para "já decidida" e "conteúdo mudou"; no cartão de nível o caso é o segundo
    return deNivel
      ? "O conteúdo mudou desde a proposta; peça de novo ao Caco"
      : "Esta proposta já foi decidida ou expirou.";
  }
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

function OQueSeraFeito({ proposta }: { proposta: PropostaAgente }) {
  if (!ehDeNivel(proposta.tipo))
    return <p className="text-xs break-words whitespace-pre-wrap">{proposta.resumo}</p>;
  const nivel = lerAcaoDeNivel(proposta.tipo, proposta.resumo ?? "");
  return (
    <>
      <p className="text-xs font-medium">{nivel.acao}</p>
      {nivel.campos.length > 0 && (
        <dl className="mt-1 space-y-0.5 text-xs">
          {nivel.campos.map((c) => (
            <div key={c.rotulo} className="flex gap-1 break-words">
              <dt className="shrink-0 text-muted-foreground">{c.rotulo}:</dt>
              <dd className="min-w-0">{c.valor}</dd>
            </div>
          ))}
        </dl>
      )}
    </>
  );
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
  const deNivel = ehDeNivel(proposta.tipo);
  return (
    <>
      <OQueSeraFeito proposta={proposta} />
      {proposta.status === "aberta" ? (
        <>
          {erro !== null && (
            <p role="alert" className="mt-2 text-xs text-destructive">
              {mensagemDoErro(erro, deNivel)}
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
