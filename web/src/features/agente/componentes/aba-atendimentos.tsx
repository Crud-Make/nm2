import { Button } from "@/ui/button";

import { useAgentes } from "../api/agentes";
import type { BuscaDoAgente } from "../busca";
import { DetalheDoAtendimento } from "./detalhe-do-atendimento";
import { ListaDeAtendimentos } from "./lista-de-atendimentos";
import { ResumoDosAtendimentos } from "./resumo-dos-atendimentos";

interface Props {
  busca: BuscaDoAgente;
  aoMudar: (mudanca: Partial<BuscaDoAgente>) => void;
}

// só leitura para admin e atendente (spec 024, cenário 10): supervisionar é da equipe
export function AbaAtendimentos({ busca, aoMudar }: Props) {
  if (busca.atendimento !== undefined)
    return (
      <DetalheDoAtendimento
        id={busca.atendimento}
        aoVoltar={() => aoMudar({ atendimento: undefined })}
      />
    );
  return (
    <div className="space-y-5">
      {busca.agente !== undefined && (
        <SoDoAgente id={busca.agente} aoVerTodos={() => aoMudar({ agente: undefined })} />
      )}
      <ResumoDosAtendimentos agente={busca.agente} />
      <ListaDeAtendimentos
        filtros={{ resultado: busca.resultado, conversa: busca.conversa, agente: busca.agente }}
        aoFiltrar={(resultado) => aoMudar({ resultado })}
        aoVerTodasAsConversas={() => aoMudar({ conversa: undefined })}
        aoAbrir={(atendimento) => aoMudar({ atendimento })}
      />
    </div>
  );
}

// com um agente criado aberto, a aba mostra só os atendimentos dele (spec 029)
function SoDoAgente({ id, aoVerTodos }: { id: string; aoVerTodos: () => void }) {
  const agentes = useAgentes();
  const nome = agentes.data?.find((a) => a.id === id)?.nome;
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
      <p>
        {nome === undefined
          ? "Só os atendimentos do agente aberto."
          : `Só os atendimentos de ${nome}.`}
      </p>
      <Button variante="contorno" className="h-8" onClick={aoVerTodos}>
        Ver os de todos os agentes
      </Button>
    </div>
  );
}
