import { Button } from "@/ui/button";

import { useCandidato } from "../api/candidatos";
import { useAvaliar } from "../api/entrevistas";
import { nota } from "../formatacao";
import { mensagemDaAcao } from "../mensagens";
import { RECOMENDACAO, type AvaliacaoEntrevista, type Entrevista } from "../rotulos";
import { Linha } from "./linha";

export function Avaliacao({ entrevista }: { entrevista: Entrevista }) {
  const avaliar = useAvaliar(entrevista.id);
  const pedida = avaliar.isSuccess && entrevista.situacaoAvaliacao === "pendente";
  // "pendente" também antes de pedir: só acompanha a fila depois do pedido feito aqui
  useCandidato(entrevista.candidatoId, pedida);
  const pronta = entrevista.situacaoAvaliacao === "pronta" && entrevista.avaliacao !== undefined;
  return (
    <div className="space-y-2">
      {pedida && (
        <p className="text-sm text-muted-foreground">Avaliação na fila. A tela atualiza sozinha.</p>
      )}
      {entrevista.situacaoAvaliacao === "falhou" && (
        <p role="status" className="text-sm text-destructive">
          A avaliação falhou. Uma nova tentativa está na fila; a transcrição continua guardada.
        </p>
      )}
      {pronta && entrevista.avaliacao !== undefined && <Notas avaliacao={entrevista.avaliacao} />}
      {!pedida && (
        <Button
          variante={pronta ? "contorno" : undefined}
          disabled={avaliar.isPending}
          onClick={() => avaliar.mutate()}
        >
          {avaliar.isPending ? "Pedindo..." : pronta ? "Avaliar de novo" : "Pedir avaliação"}
        </Button>
      )}
      {avaliar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDaAcao(avaliar.error, "Não foi possível pedir a avaliação. Tente de novo.")}
        </p>
      )}
    </div>
  );
}

function Notas({ avaliacao: a }: { avaliacao: AvaliacaoEntrevista }) {
  return (
    <div className="space-y-2 text-sm">
      <p className="text-muted-foreground">
        Sugestão da IA. Aprovar ou rejeitar continua sendo decisão da equipe.
      </p>
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
        <Linha termo="Nota geral" valor={nota(a.notaGeral)} />
        <Linha termo="Comunicação" valor={nota(a.comunicacao)} />
        <Linha termo="Conhecimento técnico" valor={nota(a.conhecimentoTecnico)} />
        <Linha termo="Postura" valor={nota(a.postura)} />
        <Linha termo="Adequação à vaga" valor={nota(a.adequacaoVaga)} />
        {a.recomendacao !== undefined && (
          <Linha termo="Recomendação" valor={RECOMENDACAO[a.recomendacao]} />
        )}
      </dl>
      {a.resumo !== undefined && <p>{a.resumo}</p>}
      <Lista titulo="Pontos fortes" itens={a.pontosFortes} />
      <Lista titulo="Pontos fracos" itens={a.pontosFracos} />
      <Lista titulo="Perguntas não respondidas" itens={a.perguntasNaoRespondidas} />
    </div>
  );
}

function Lista({ titulo, itens }: { titulo: string; itens: string[] | undefined }) {
  if (itens === undefined || itens.length === 0) return null;
  return (
    <div>
      <p className="text-xs text-muted-foreground">{titulo}</p>
      <ul className="list-disc pl-5">
        {itens.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </div>
  );
}
