import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAgentes, type Agente } from "../api/agentes";
import type { BuscaDoAgente } from "../busca";
import { precisaDoLeitor } from "../formatacao";
import { AbaAtendimentos } from "./aba-atendimentos";
import { AbasDoAgente } from "./abas-do-agente";
import { MateriaisDoAtendimento } from "./materiais-do-atendimento";
import { SecaoDoPapel } from "./secao-do-papel";
import { UsoDoMes } from "./uso-do-mes";

interface Props {
  admin: boolean;
  busca: BuscaDoAgente;
  aoMudar: (mudanca: Partial<BuscaDoAgente>) => void;
}

export function TelaDoAgente({ admin, busca, aoMudar }: Props) {
  const consulta = useAgentes();
  return (
    <main className="max-w-3xl space-y-6 p-4 md:px-10 md:py-8">
      <div className="space-y-1">
        <h1 className="text-lg font-semibold">Agente</h1>
        {busca.aba !== "atendimentos" && <ComoMudar admin={admin} />}
      </div>
      <UsoDoMes />
      <AbasDoAgente aba={busca.aba} aoMudar={aoMudar} />
      {busca.aba === "atendimentos" ? (
        <AbaAtendimentos busca={busca} aoMudar={aoMudar} />
      ) : consulta.isPending ? (
        <Carregando rotulo="Lendo o agente">
          <div className="divide-y border-y">
            <Esqueleto className="my-4 h-40 w-full" />
            <Esqueleto className="my-4 h-40 w-full" />
          </div>
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler o agente deste escritório."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhum papel criado neste escritório" />
      ) : (
        <ListaDePapeis agentes={consulta.data} admin={admin} />
      )}
      {busca.aba !== "atendimentos" && <MateriaisDoAtendimento admin={admin} />}
    </main>
  );
}

function ListaDePapeis({ agentes, admin }: { agentes: Agente[]; admin: boolean }) {
  return (
    <ul className="divide-y border-y">
      {agentes.map((agente) => (
        <SecaoDoPapel
          key={agente.papel}
          agente={agente}
          admin={admin}
          semLeitor={precisaDoLeitor(agente.papel, agentes)}
        />
      ))}
    </ul>
  );
}

// só na Configuração: na aba Atendimentos ninguém edita nada (spec 024, cenário 10)
function ComoMudar({ admin }: { admin: boolean }) {
  return (
    <p className="text-sm text-muted-foreground">
      As instruções mudam num rascunho; a versão publicada segue atendendo até você publicar. Ligar,
      desligar e publicar valem a partir da próxima mensagem do cliente.
      {!admin && " Só um admin liga, desliga ou muda as instruções."}
    </p>
  );
}
