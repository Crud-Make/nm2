import { cn } from "cn";

import { useNumerosDaAgenda } from "../../api/eventos";
import { diaEHora } from "./datas";

function Numero({
  rotulo,
  valor,
  alerta,
  dica,
}: {
  rotulo: string;
  valor: string | number;
  alerta?: boolean;
  dica?: string;
}) {
  return (
    <span title={dica} className="flex items-baseline gap-1.5">
      <span className={cn("font-semibold tabular-nums", alerta && "text-destructive")}>
        {valor}
      </span>
      <span className="text-muted-foreground">{rotulo}</span>
    </span>
  );
}

export function FaixaDeNumeros() {
  const { data } = useNumerosDaAgenda();
  if (!data) return null;
  const proxima = data.proximaReuniao;
  return (
    <div aria-label="Números da agenda" className="flex flex-wrap gap-x-5 gap-y-1 text-sm">
      <Numero rotulo="eventos hoje" valor={data.hoje} />
      <Numero rotulo="reuniões na semana" valor={data.reunioesSemana} />
      <Numero rotulo="tarefas atrasadas" valor={data.atrasadas} alerta={data.atrasadas > 0} />
      <Numero
        rotulo={proxima ? "próxima reunião" : "sem reunião marcada"}
        valor={proxima ? diaEHora.format(new Date(proxima.inicio)).replace(", ", " ") : "—"}
        dica={proxima?.titulo}
      />
    </div>
  );
}
