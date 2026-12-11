import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { diaDe, diasDaGrade, porDia, proximoMes } from "../datas";
import { useRotuloDoTipo } from "../api/audiencias";
import { CORES_DO_SEMAFORO, type AudienciaDaLista } from "../rotulos";
import { Icone } from "./icones";

const MESES = [
  "janeiro",
  "fevereiro",
  "março",
  "abril",
  "maio",
  "junho",
  "julho",
  "agosto",
  "setembro",
  "outubro",
  "novembro",
  "dezembro",
];
const SEMANA = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"];
const SELETOR = "h-8 rounded-md bg-transparent px-2 text-base font-semibold";

interface Props {
  itens: AudienciaDaLista[];
  mes: string;
  aoMudarMes: (mes: string) => void;
  aoEscolherDia: (dia: string) => void;
}

function MesEAno({ mes, aoMudarMes }: Pick<Props, "mes" | "aoMudarMes">) {
  const ano = Number(mes.slice(0, 4));
  const indice = Number(mes.slice(5, 7)) - 1;
  const ir = (a: number, m: number) => aoMudarMes(`${a}-${String(m + 1).padStart(2, "0")}`);
  const anos = Array.from({ length: 7 }, (_, i) => ano - 3 + i);
  return (
    <div className="flex items-center gap-1.5">
      <select
        aria-label="Mês"
        className={cn(SELETOR, "capitalize")}
        value={indice}
        onChange={(e) => ir(ano, Number(e.target.value))}
      >
        {MESES.map((m, i) => (
          <option key={m} value={i}>
            {m}
          </option>
        ))}
      </select>
      <select
        aria-label="Ano"
        className={cn(SELETOR, "text-muted-foreground")}
        value={ano}
        onChange={(e) => ir(Number(e.target.value), indice)}
      >
        {anos.map((a) => (
          <option key={a} value={a}>
            {a}
          </option>
        ))}
      </select>
    </div>
  );
}

function Navegar({ mes, aoMudarMes, hoje }: Pick<Props, "mes" | "aoMudarMes"> & { hoje: string }) {
  const seta = "h-7 w-7 rounded-full px-0";
  return (
    <div className="flex items-center gap-2">
      <Button
        variante="contorno"
        className="h-8 text-xs"
        onClick={() => aoMudarMes(hoje.slice(0, 7))}
      >
        Hoje
      </Button>
      <div className="flex items-center gap-0.5 rounded-full border p-0.5">
        <Button
          variante="fantasma"
          aria-label="Mês anterior"
          className={seta}
          onClick={() => aoMudarMes(proximoMes(mes, -1))}
        >
          <Icone nome="esquerda" className="h-3.5 w-3.5" />
        </Button>
        <Button
          variante="fantasma"
          aria-label="Próximo mês"
          className={seta}
          onClick={() => aoMudarMes(proximoMes(mes, 1))}
        >
          <Icone nome="direita" className="h-3.5 w-3.5" />
        </Button>
      </div>
    </div>
  );
}

function Pontos({ doDia }: { doDia: AudienciaDaLista[] }) {
  const tipo = useRotuloDoTipo();
  if (doDia.length === 0) return null;
  return (
    <>
      <span className="mt-0.5 flex flex-wrap gap-0.5">
        {doDia.slice(0, 6).map((a) => (
          <span
            key={a.id}
            title={`${tipo(a.tipo)} — ${a.cliente.nome}`}
            className={cn("h-1.5 w-1.5 rounded-full", CORES_DO_SEMAFORO[a.semaforo.cor].ponto)}
          />
        ))}
      </span>
      <span className="mt-auto text-[10px] text-muted-foreground">
        {doDia.length} audiência{doDia.length > 1 ? "s" : ""}
      </span>
    </>
  );
}

function Dia(p: {
  dia: string;
  doMes: boolean;
  hoje: boolean;
  doDia: AudienciaDaLista[];
  aoEscolher: () => void;
}) {
  return (
    <button
      type="button"
      aria-label={`Dia ${Number(p.dia.slice(8))}: ${p.doDia.length} audiência(s)`}
      onClick={() => p.doDia.length > 0 && p.aoEscolher()}
      className={cn(
        "flex min-h-[64px] flex-col gap-0.5 rounded-lg border p-1 text-left transition-colors",
        p.doMes ? "border-border hover:bg-pairar" : "border-transparent",
      )}
    >
      <span
        className={cn(
          "inline-flex h-5 w-5 items-center justify-center rounded-full text-[11px] font-medium",
          !p.doMes && "text-muted-foreground/40",
          p.hoje && "bg-primary font-bold text-primary-foreground",
        )}
      >
        {Number(p.dia.slice(8))}
      </span>
      <Pontos doDia={p.doDia} />
    </button>
  );
}

// um ponto por audiência na cor do semáforo (spec 033, cenário 11)
export function VistaDoMes({ itens, mes, aoMudarMes, aoEscolherDia }: Props) {
  const [hoje] = useState(() => diaDe(new Date()));
  const doDia = porDia(itens);
  return (
    <section className="rounded-lg border bg-card p-4">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <MesEAno mes={mes} aoMudarMes={aoMudarMes} />
        <Navegar mes={mes} aoMudarMes={aoMudarMes} hoje={hoje} />
      </div>
      <div className="mb-1.5 grid grid-cols-7 gap-1.5">
        {SEMANA.map((d) => (
          <div
            key={d}
            className="py-1 text-center text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
          >
            {d}
          </div>
        ))}
      </div>
      <div className="grid grid-cols-7 gap-1.5">
        {diasDaGrade(mes).map((dia) => (
          <Dia
            key={dia}
            dia={dia}
            doMes={dia.startsWith(mes)}
            hoje={dia === hoje}
            doDia={doDia.get(dia) ?? []}
            aoEscolher={() => aoEscolherDia(dia)}
          />
        ))}
      </div>
    </section>
  );
}
