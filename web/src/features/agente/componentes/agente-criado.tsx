import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import type { Agente } from "../api/agentes";
import { useEditarCadastro } from "../api/cadastro";
import { mensagemDoErro } from "../formatacao";
import { CadastroDoAgente } from "./cadastro-do-agente";
import { MateriaisDoAgente } from "./materiais-do-agente";
import { OndeAtende } from "./onde-atende";
import { SecaoDoPapel } from "./secao-do-papel";

interface Props {
  agentes: Agente[];
  id: string;
  admin: boolean;
  aoVoltar: () => void;
  travar: (conteudo: ReactNode) => ReactNode;
}

// um agente criado abre o mesmo que o Atendimento tem, mais cadastro e onde atende (spec 029)
export function AgenteCriado({ agentes, id, admin, aoVoltar, travar }: Props) {
  const agente = agentes.find(
    (a) => a.id === id && a.arquivadoEm === undefined,
  );
  return (
    <div className="space-y-5">
      <Button variante="fantasma" className="-ml-2 h-8 px-2" onClick={aoVoltar}>
        Voltar para todos os agentes
      </Button>
      {agente === undefined ? (
        <EstadoVazio titulo="Este agente não existe mais ou foi arquivado" />
      ) : (
        <>
          <ul className="border-y">
            <SecaoDoPapel agente={agente} admin={admin} semLeitor={false} />
          </ul>
          <Cadastro agente={agente} id={id} admin={admin} />
          <OndeAtende id={id} salvos={agente.numeros} admin={admin} />
          {travar(
            <MateriaisDoAgente
              papel={id}
              nome={agente.nome ?? "o agente"}
              admin={admin}
            />,
          )}
        </>
      )}
    </div>
  );
}

function Cadastro({
  agente,
  id,
  admin,
}: {
  agente: Agente;
  id: string;
  admin: boolean;
}) {
  const [editando, setEditando] = useState(false);
  const editar = useEditarCadastro(id);
  return (
    <section aria-labelledby="cadastro-do-agente" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="cadastro-do-agente" className="text-base font-semibold">
          Mensagens de cliente que são dele
        </h2>
        {admin && !editando && (
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => setEditando(true)}
          >
            Editar cadastro
          </Button>
        )}
      </div>
      {editando ? (
        <CadastroDoAgente
          inicial={{
            nome: agente.nome ?? "",
            assunto: agente.assunto ?? "",
            exemplos: agente.exemplos ?? [],
          }}
          rotulo="Salvar cadastro"
          salvando={editar.isPending}
          erro={
            editar.isError
              ? mensagemDoErro(editar.error, { padrao: ERRO })
              : undefined
          }
          aoSalvar={(cadastro) =>
            editar.mutate(cadastro, { onSuccess: () => setEditando(false) })
          }
          aoCancelar={() => {
            editar.reset();
            setEditando(false);
          }}
        />
      ) : (
        <Exemplos exemplos={agente.exemplos ?? []} />
      )}
    </section>
  );
}

function Exemplos({ exemplos }: { exemplos: string[] }) {
  return (
    <ol className="list-decimal space-y-1 pl-5 text-sm text-texto-2">
      {exemplos.map((exemplo, i) => (
        // a ordem é a do cadastro; a posição é a identidade
        <li key={i}>{exemplo}</li>
      ))}
    </ol>
  );
}

const ERRO = "Não foi possível salvar o cadastro. Tente de novo.";
