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
    <div className="space-y-8">
      <ResumoDosAtendimentos />
      <ListaDeAtendimentos
        filtros={{ resultado: busca.resultado, conversa: busca.conversa }}
        aoFiltrar={(resultado) => aoMudar({ resultado })}
        aoVerTodasAsConversas={() => aoMudar({ conversa: undefined })}
        aoAbrir={(atendimento) => aoMudar({ atendimento })}
      />
    </div>
  );
}
