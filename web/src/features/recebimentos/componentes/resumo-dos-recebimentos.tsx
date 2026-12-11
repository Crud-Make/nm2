import type { Indicadores } from "../indicadores";
import { dinheiro } from "../formatacao";

export function ResumoDosRecebimentos({
  indicadores,
}: {
  indicadores: Indicadores;
}) {
  return (
    <section
      aria-label="Resumo do período"
      className="space-y-1 border-t border-border pt-4 text-sm"
    >
      <h2 className="font-medium">Resumo do período</h2>
      <p>
        Existem{" "}
        <strong>
          {indicadores.totalAdministrativos} benefícios administrativos
        </strong>{" "}
        aguardando pagamento. Há <strong>{indicadores.totalRpvs} RPVs</strong> e{" "}
        <strong>{indicadores.totalPrecatorios} precatórios</strong> em fase de
        liberação.
      </p>
      {indicadores.rpvsAtrasados > 0 && (
        <p className="text-destructive">
          <strong>{indicadores.rpvsAtrasados} RPVs</strong> já ultrapassaram o
          prazo esperado.
        </p>
      )}
      {indicadores.administrativosAtrasados > 0 && (
        <p className="text-destructive">
          <strong>
            {indicadores.administrativosAtrasados} benefícios administrativos
          </strong>{" "}
          passaram da data prevista de pagamento.
        </p>
      )}
      <p>
        Nos próximos 30 dias há previsão de liberação de{" "}
        <strong>{dinheiro(indicadores.valorProximos30)}</strong>.
      </p>
      <p className="text-muted-foreground">
        Hoje é só cálculo direto dos dados.
      </p>
    </section>
  );
}
