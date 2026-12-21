import { cn } from "cn";

import { Esqueleto } from "@/ui/estado";

import { useChaveDoCaco, useTrocarChaveDoCaco } from "../api/permissoes";

const LIGADA =
  "O Caco conta, filtra e agrupa as tarefas do histórico do ClickUp pela fotografia de referência, com o número exato e a assinatura da consulta. Cada pessoa só vê os registros que pode ver.";
const DESLIGADA =
  "O Caco não consulta o histórico do ClickUp: perguntas de contagem vão para o acervo, que só traz trechos parecidos e nunca apresenta estimativa como contagem exata.";

// spec 094, cenário 33: a chave vale para o escritório inteiro, sem deploy, e a troca é auditada
export function ChaveDoCaco() {
  const chave = useChaveDoCaco();
  const trocar = useTrocarChaveDoCaco();
  if (chave.isPending) return <Esqueleto className="h-12 w-full max-w-2xl" />;
  if (chave.isError)
    return (
      <p role="alert" className="text-sm text-destructive">
        {chave.error.message}{" "}
        <button type="button" className="underline" onClick={() => void chave.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  const ligada = trocar.isPending ? trocar.variables : chave.data;
  return (
    <div className="max-w-2xl space-y-1">
      <Interruptor
        ligada={ligada}
        ocupado={trocar.isPending}
        aoTrocar={() => trocar.mutate(!chave.data)}
      />
      <p className="text-sm text-muted-foreground">{ligada ? LIGADA : DESLIGADA}</p>
      {trocar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {trocar.error.message}
        </p>
      )}
    </div>
  );
}

function Interruptor(p: { ligada: boolean; ocupado: boolean; aoTrocar: () => void }) {
  return (
    <div className="flex items-center gap-3">
      <button
        type="button"
        role="switch"
        aria-checked={p.ligada}
        aria-label="Consulta estruturada do Caco"
        disabled={p.ocupado}
        onClick={p.aoTrocar}
        className={cn(
          "relative h-6 w-11 shrink-0 rounded-full transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-60",
          p.ligada ? "bg-[#001b7f] dark:bg-[#349dff]" : "bg-muted",
        )}
      >
        <span
          className={cn(
            "absolute top-0.5 left-0.5 h-5 w-5 rounded-full bg-white transition-transform",
            p.ligada && "translate-x-5",
          )}
        />
      </button>
      <span className="text-sm font-medium">
        Consulta estruturada do Caco: {p.ligada ? "ligada" : "desligada"}
      </span>
    </div>
  );
}
