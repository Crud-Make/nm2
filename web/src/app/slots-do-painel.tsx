import { MetaDoPeriodo, usePainelFinanceiro } from "@/features/financeiro";
import { PreparoIa } from "@/features/audiencias";
import type { SlotsDoPainel } from "@/features/painel";
import { AcoesRapidasDaTarefa, NovaTarefa } from "@/features/tarefas";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

// spec 072: o Meu Painel não importa outra feature; a rota junta as peças de tarefas, audiências e financeiro
function MetaEEquipe(p: { periodo: "mensal" | "semanal"; admin: boolean; euId: string }) {
  const consulta = usePainelFinanceiro(p.periodo);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando a meta">
        <Esqueleto className="h-40" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar a meta do período."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return <MetaDoPeriodo painel={consulta.data} admin={p.admin} euId={p.euId} />;
}

export function slotsDoPainel(
  euId: string,
  admin: boolean,
  abrir?: (destino: string) => void,
): SlotsDoPainel {
  return {
    abrir,
    novaTarefa: ({ aoFechar }) => <NovaTarefa euId={euId} aoFechar={aoFechar} />,
    acoesDaTarefa: ({ id, status }) => <AcoesRapidasDaTarefa id={id} status={status} />,
    preparoDaAudiencia: ({ audienciaId }) => <PreparoIa audienciaId={audienciaId} />,
    metaEEquipe: ({ periodo }) => <MetaEEquipe periodo={periodo} admin={admin} euId={euId} />,
  };
}
