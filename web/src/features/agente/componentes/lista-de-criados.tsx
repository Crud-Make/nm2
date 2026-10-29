import { useState } from "react";

import { Button } from "@/ui/button";

import type { Agente } from "../api/agentes";
import { useCriarAgente } from "../api/cadastro";
import { mensagemDoErro } from "../formatacao";
import { CadastroDoAgente } from "./cadastro-do-agente";
import { LinhaDoArquivado, LinhaDoCriado } from "./linha-do-criado";

interface Props {
  // os criados da lista do servidor, arquivados por último
  criados: Agente[];
  admin: boolean;
  aoAbrir: (id: string) => void;
}

const comId = (agente: Agente): agente is Agente & { id: string } => agente.id !== undefined;

// agentes que o escritório cria, cada um com nome, assunto e exemplos (spec 029)
export function ListaDeCriados({ criados, admin, aoAbrir }: Props) {
  const [criando, setCriando] = useState(false);
  const ativos = criados.filter((a) => a.arquivadoEm === undefined).filter(comId);
  const arquivados = criados.filter((a) => a.arquivadoEm !== undefined);
  return (
    <section aria-labelledby="agentes-criados" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="space-y-1">
          <h2 id="agentes-criados" className="text-base font-semibold">
            Agentes criados
          </h2>
          <p className="text-sm text-muted-foreground">
            A mensagem do cliente vai para o agente do assunto dela; sem nenhum ligado, o
            Atendimento automático responde tudo.
          </p>
        </div>
        {admin && !criando && <Button onClick={() => setCriando(true)}>Novo agente</Button>}
      </div>
      {criando && <NovoAgente aoFechar={() => setCriando(false)} aoCriar={aoAbrir} />}
      {ativos.length === 0 ? (
        <p className="border-y py-4 text-sm text-muted-foreground">Nenhum agente criado ainda.</p>
      ) : (
        <ul aria-label="Agentes criados" className="divide-y border-y">
          {ativos.map((agente) => (
            <LinhaDoCriado key={agente.id} agente={agente} admin={admin} aoAbrir={aoAbrir} />
          ))}
        </ul>
      )}
      {arquivados.length > 0 && <Arquivados agentes={arquivados} />}
    </section>
  );
}

// recolhidos no fim: saíram da escolha, mas ficam registrados
function Arquivados({ agentes }: { agentes: Agente[] }) {
  return (
    <details className="text-sm">
      <summary className="cursor-pointer py-2 text-muted-foreground tabular-nums">
        Arquivados ({agentes.length})
      </summary>
      <ul className="divide-y border-y">
        {agentes.map((agente) => (
          <LinhaDoArquivado key={agente.id} agente={agente} />
        ))}
      </ul>
    </details>
  );
}

interface PropsDoNovo {
  aoFechar: () => void;
  aoCriar: (id: string) => void;
}

// criado, abre direto nele: as instruções da versão 1 são o próximo passo
function NovoAgente({ aoFechar, aoCriar }: PropsDoNovo) {
  const criar = useCriarAgente();
  return (
    <div className="border-t py-4">
      <CadastroDoAgente
        rotulo="Criar agente"
        salvando={criar.isPending}
        erro={
          criar.isError
            ? mensagemDoErro(criar.error, { padrao: "Não foi possível criar. Tente de novo." })
            : undefined
        }
        aoSalvar={(cadastro) =>
          criar.mutate(cadastro, {
            onSuccess: (novo) => (novo.id === undefined ? aoFechar() : aoCriar(novo.id)),
          })
        }
        aoCancelar={aoFechar}
      />
    </div>
  );
}
