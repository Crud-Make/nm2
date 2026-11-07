import { TETO_DO_PERIODO } from "../api/periodo";

// Calendário e Gantt trazem até 500 tarefas do período; acima disso, a tela diz que faltam
export function AvisoDoTeto({ total }: { total: number }) {
  if (total <= TETO_DO_PERIODO) return null;
  return (
    <p role="status" className="text-sm text-texto-2">
      Mostrando {TETO_DO_PERIODO} de {total} tarefas; refine o filtro
    </p>
  );
}
