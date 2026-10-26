import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAgentes } from "../api/agentes";
import { MateriaisDoAtendimento } from "./materiais-do-atendimento";
import { SecaoDoPapel } from "./secao-do-papel";

export function TelaDoAgente({ admin }: { admin: boolean }) {
  const consulta = useAgentes();
  return (
    <main className="max-w-3xl space-y-6 p-4 md:px-10 md:py-8">
      <div className="space-y-1">
        <h1 className="text-lg font-semibold">Agente</h1>
        <p className="text-sm text-muted-foreground">
          As instruções mudam num rascunho; a versão publicada segue atendendo até você publicar.
          Ligar, desligar e publicar valem a partir da próxima mensagem do cliente.
          {!admin && " Só um admin liga, desliga ou muda as instruções."}
        </p>
      </div>
      {consulta.isPending ? (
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
        <ul className="divide-y border-y">
          {consulta.data.map((agente) => (
            <SecaoDoPapel key={agente.papel} agente={agente} admin={admin} />
          ))}
        </ul>
      )}
      <MateriaisDoAtendimento admin={admin} />
    </main>
  );
}
