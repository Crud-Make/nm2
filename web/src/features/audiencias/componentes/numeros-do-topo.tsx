import { cn } from "cn";

import { Esqueleto } from "@/ui/estado";

import { useResumo } from "../api/audiencias";

type Tom = "destaque" | "neutro" | "atencao" | "erro" | "ok";

const TONS: Record<Tom, string> = {
  destaque: "text-primary",
  neutro: "text-foreground",
  atencao: "text-amber-600 dark:text-amber-400",
  erro: "text-destructive",
  ok: "text-emerald-600 dark:text-emerald-400",
};

function Numero(p: { rotulo: string; valor: number | string; tom?: Tom; alerta?: boolean }) {
  return (
    <span className="flex items-baseline gap-1.5 whitespace-nowrap">
      <strong
        className={cn(
          "text-base font-semibold tabular-nums",
          p.alerta === false ? "text-foreground" : TONS[p.tom ?? "neutro"],
        )}
      >
        {p.valor}
      </strong>
      <span className="text-xs text-muted-foreground">{p.rotulo}</span>
    </span>
  );
}

function Falhou({ aoTentar }: { aoTentar: () => void }) {
  return (
    <p className="text-xs text-destructive">
      Não foi possível carregar os números.{" "}
      <button type="button" className="underline" onClick={aoTentar}>
        Tentar de novo
      </button>
    </p>
  );
}

// os números do topo vêm prontos da API (spec 033, cenário 10)
export function NumerosDoTopo() {
  const resumo = useResumo();
  if (resumo.isPending) return <Esqueleto className="h-6 w-full max-w-2xl" />;
  if (resumo.isError) return <Falhou aoTentar={() => void resumo.refetch()} />;
  const r = resumo.data;
  return (
    <div className="flex flex-wrap items-baseline gap-x-5 gap-y-1">
      <Numero rotulo="hoje" valor={r.hoje} tom="destaque" />
      <Numero rotulo="próximas" valor={r.proximas} tom="destaque" />
      <Numero rotulo="em preparação" valor={r.emPreparacao} />
      <Numero
        rotulo="com pendências"
        valor={r.comPendencias}
        tom="atencao"
        alerta={r.comPendencias > 0}
      />
      <Numero
        rotulo="sem cliente confirmado"
        valor={r.semClienteConfirmado}
        tom="erro"
        alerta={r.semClienteConfirmado > 0}
      />
      {/* as testemunhas chegam na 033-B; até lá a API devolve 0, que não é verdade */}
      <Numero rotulo="testemunhas pendentes: ainda não disponível" valor="—" />
      <Numero rotulo="preparação concluída" valor={r.preparacaoConcluida} tom="ok" />
    </div>
  );
}
