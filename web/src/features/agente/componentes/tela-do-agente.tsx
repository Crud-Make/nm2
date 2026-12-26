import type { ReactNode } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAgentes, type Agente } from "../api/agentes";
import type { BuscaDoAgente } from "../busca";
import { precisaDoLeitor } from "../formatacao";
import { AbaAtendimentos } from "./aba-atendimentos";
import { AbasDoAgente } from "./abas-do-agente";
import { AgenteCriado } from "./agente-criado";
import { ListaDeCriados } from "./lista-de-criados";
import { MateriaisDoAgente } from "./materiais-do-agente";
import { SecaoDoPapel } from "./secao-do-papel";
import { UsoDoMes } from "./uso-do-mes";

interface Props {
  admin: boolean;
  busca: BuscaDoAgente;
  aoMudar: (mudanca: Partial<BuscaDoAgente>) => void;
  // a senha do segundo cérebro (spec 065) também vem pela rota
  travar?: (conteudo: ReactNode) => ReactNode;
}

export function TelaDoAgente({
  admin,
  busca,
  aoMudar,
  travar = (c) => c,
}: Props) {
  return (
    <main className="max-w-6xl space-y-3 px-4 pt-3 pb-4">
      <div className="space-y-1">
        <h1 className="text-xl font-semibold">Agente</h1>
        {busca.aba === undefined && <ComoMudar admin={admin} />}
      </div>
      <UsoDoMes />
      <AbasDoAgente aba={busca.aba} aoMudar={aoMudar} />
      {busca.aba === "atendimentos" && (
        <AbaAtendimentos busca={busca} aoMudar={aoMudar} />
      )}
      {busca.aba === undefined && (
        <Configuracao
          admin={admin}
          travar={travar}
          aberto={busca.agente}
          aoAbrir={(agente) => aoMudar({ agente })}
        />
      )}
    </main>
  );
}

interface PropsDaConfiguracao {
  admin: boolean;
  // id do agente criado aberto; ausente = a lista
  aberto: string | undefined;
  aoAbrir: (id: string | undefined) => void;
  // os materiais leem a base de conhecimento, que a senha do cérebro trava
  travar: (conteudo: ReactNode) => ReactNode;
}

function Configuracao({ admin, aberto, aoAbrir, travar }: PropsDaConfiguracao) {
  const consulta = useAgentes();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o agente">
        <div className="divide-y border-y">
          <Esqueleto className="my-4 h-40 w-full" />
          <Esqueleto className="my-4 h-40 w-full" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler o agente deste escritório."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (aberto !== undefined) {
    return (
      <AgenteCriado
        agentes={consulta.data}
        id={aberto}
        admin={admin}
        aoVoltar={() => aoAbrir(undefined)}
        travar={travar}
      />
    );
  }
  return (
    <ListaDeAgentes
      agentes={consulta.data}
      admin={admin}
      aoAbrir={aoAbrir}
      travar={travar}
    />
  );
}

interface PropsDaLista {
  agentes: Agente[];
  admin: boolean;
  aoAbrir: (id: string) => void;
  travar: (conteudo: ReactNode) => ReactNode;
}

// os papéis do sistema como antes; os criados abaixo, cada um abre a própria página
function ListaDeAgentes({ agentes, admin, aoAbrir, travar }: PropsDaLista) {
  const sistema = agentes.filter((a) => a.papel !== "criado");
  return (
    <div className="space-y-5">
      {sistema.length === 0 ? (
        <EstadoVazio titulo="Nenhum papel criado neste escritório" />
      ) : (
        <ul className="grid items-start gap-3 xl:grid-cols-2">
          {sistema.map((agente) => (
            <SecaoDoPapel
              key={agente.papel}
              agente={agente}
              admin={admin}
              semLeitor={precisaDoLeitor(agente.papel, agentes)}
            />
          ))}
        </ul>
      )}
      {travar(
        <MateriaisDoAgente
          papel="atendimento"
          nome="o Atendimento"
          admin={admin}
        />,
      )}
      <ListaDeCriados
        criados={agentes.filter((a) => a.papel === "criado")}
        admin={admin}
        aoAbrir={aoAbrir}
      />
    </div>
  );
}

// só na Configuração: na aba Atendimentos ninguém edita nada (spec 024, cenário 10)
function ComoMudar({ admin }: { admin: boolean }) {
  return (
    <p className="max-w-4xl text-xs text-muted-foreground">
      As instruções mudam num rascunho; a versão publicada segue atendendo até
      você publicar. Ligar, desligar e publicar valem a partir da próxima
      mensagem do cliente.
      {!admin && " Só um admin liga, desliga ou muda as instruções."}
    </p>
  );
}
