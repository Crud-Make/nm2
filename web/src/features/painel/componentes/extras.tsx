import { useTempoMedioDeResposta } from "../api/extras";

export function segundosLegiveis(s: number): string {
  const total = Math.round(s);
  if (total < 60) return `${total} s`;
  const min = Math.floor(total / 60);
  if (min < 60) return total % 60 === 0 ? `${min} min` : `${min} min ${total % 60} s`;
  return `${Math.floor(min / 60)} h ${min % 60} min`;
}

export function TempoMedioDeResposta() {
  const consulta = useTempoMedioDeResposta();
  let valor = "Sem atendimento nos últimos 30 dias";
  if (consulta.isPending) valor = "…";
  else if (consulta.isError) valor = "Não deu para carregar";
  else if (consulta.data !== undefined) valor = segundosLegiveis(consulta.data);
  return (
    <div className="rounded-xl border bg-card p-4">
      <p className="text-xs text-muted-foreground">Tempo médio de resposta</p>
      <p className="mt-1 text-2xl font-semibold tabular-nums">{valor}</p>
      <p className="text-xs text-muted-foreground">Primeira resposta ao cliente, últimos 30 dias</p>
    </div>
  );
}
