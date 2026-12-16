import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useHistorico } from "../api/pasta-central";
import { dataEHora } from "./formatos";
import { HistoricoImportado } from "./historico-importado";

// quem mexeu na pasta (pessoa ou Caco), o quê e quando, do mais novo ao mais velho (spec 077, item 6)
export function AbaHistorico({ pastaId }: { pastaId: string }) {
  return (
    <>
      <Alteracoes pastaId={pastaId} />
      <HistoricoImportado pastaId={pastaId} />
    </>
  );
}

function Alteracoes({ pastaId }: { pastaId: string }) {
  const historico = useHistorico(pastaId);
  if (historico.isPending) {
    return (
      <Carregando rotulo="Carregando histórico">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (historico.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o histórico. Tente de novo."
        aoTentar={() => void historico.refetch()}
      />
    );
  }
  if (historico.data.length === 0) {
    return <EstadoVazio titulo="Nenhuma alteração registrada ainda" />;
  }
  return (
    <ul className="divide-y rounded-md border">
      {historico.data.map((h) => (
        <li key={h.id} className="flex gap-3 p-3 text-sm">
          <span className="w-32 shrink-0 text-xs text-muted-foreground tabular-nums">
            {dataEHora(h.criadoEm)}
          </span>
          <span className="min-w-0">
            <span className="font-medium">{h.autorNome}</span> {h.acao}
          </span>
        </li>
      ))}
    </ul>
  );
}
