import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useFicha } from "../api/processos";
import { DIAS_PARA_PARADO, dataBr, formatarCnj, rotuloDaSituacao } from "../formatacao";
import type { FichaProcesso } from "../tipos";
import { ClienteDoProcesso } from "./cliente-do-processo";
import { DadosDoProcesso } from "./dados-do-processo";
import { InsightsIa } from "./insights-ia";
import { LinhaDoTempo } from "./linha-do-tempo";

interface Props {
  id: string;
  aviso?: string;
  aoVoltar: () => void;
}

export function FichaDoProcesso({ id, aviso, aoVoltar }: Props) {
  const consulta = useFicha(id);
  if (consulta.isPending) return <CarregandoFicha />;
  if (consulta.isLoadingError) {
    return ehStatus(consulta.error, 404) ? (
      <EstadoVazio titulo="Processo não encontrado">
        Ele pode ter sido de outro escritório ou o link está errado.
      </EstadoVazio>
    ) : (
      <EstadoErro
        mensagem="Não foi possível abrir este processo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const f = consulta.data;
  return (
    <article className="h-full space-y-4 overflow-y-auto p-4">
      <Button variante="fantasma" className="-ml-2 h-8 md:hidden" onClick={aoVoltar}>
        Voltar para a lista
      </Button>
      {aviso !== undefined && (
        <p role="status" className="text-sm text-muted-foreground">
          {aviso}
        </p>
      )}
      <AvisoDeFalha consulta={consulta} />
      <Cabecalho ficha={f} />
      <ClienteDoProcesso ficha={f} />
      <DadosDoProcesso processo={f} />
      <InsightsIa processoId={f.id} />
      <LinhaDoTempo processoId={f.id} itens={f.linhaDoTempo} />
    </article>
  );
}

function Cabecalho({ ficha: f }: { ficha: FichaProcesso }) {
  const parado =
    f.situacao === "ativo" && f.diasParado !== undefined && f.diasParado > DIAS_PARA_PARADO;
  return (
    <header className="space-y-1">
      <h2 className="text-base font-semibold tabular-nums">{formatarCnj(f.numeroCnj)}</h2>
      <p className="text-sm text-texto-2">
        {f.tribunal ?? "Tribunal não identificado pelo número"} · {rotuloDaSituacao(f.situacao)}
        {f.segredoJustica && " · Segredo de justiça"}
      </p>
      <p className="flex flex-wrap gap-x-4 text-xs text-muted-foreground tabular-nums">
        <span>
          Última movimentação:{" "}
          {f.ultimaMovimentacao === undefined ? "nenhuma" : dataBr(f.ultimaMovimentacao)}
        </span>
        {f.diasParado !== undefined && (
          <span className={parado ? "font-medium text-atencao" : undefined}>
            Parado há {f.diasParado} {f.diasParado === 1 ? "dia" : "dias"}
          </span>
        )}
        {f.proximoPrazo !== undefined && <span>Próximo prazo: {dataBr(f.proximoPrazo)}</span>}
      </p>
    </header>
  );
}

function CarregandoFicha() {
  return (
    <Carregando rotulo="Carregando processo">
      <div className="space-y-3 p-4">
        <Esqueleto className="h-5 w-2/5" />
        <Esqueleto className="h-4 w-3/5" />
        <Esqueleto className="h-16 w-full" />
        <Esqueleto className="h-40 w-full" />
      </div>
    </Carregando>
  );
}
