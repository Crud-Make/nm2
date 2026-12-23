import { cn } from "cn";
import { useState } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAudiencias, useTituloDa } from "../api/audiencias";
import {
  diaDe,
  diasDaGrade,
  faixaDe,
  inicioDoDia,
  porDia,
  proximoMes,
  rotuloDoMes,
} from "../datas";
import type { AudienciaDaLista } from "../rotulos";

const SEMANA = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"];
const BOTAO = "h-7 rounded-md text-(--agenda-marinho-texto) hover:bg-white/10";

interface Acoes {
  aoAbrir: (a: AudienciaDaLista) => void;
  aoNovaEm: (dataHora: string) => void;
}

function Navegacao(p: { mes: string; hoje: string; aoMudar: (mes: string) => void }) {
  return (
    <div className="flex items-center justify-between gap-2 rounded-lg bg-(--agenda-marinho) px-3 py-1">
      <h2 className="text-sm font-semibold text-(--agenda-marinho-texto) first-letter:uppercase">
        {rotuloDoMes(p.mes)}
      </h2>
      <div className="flex items-center gap-1">
        <button
          type="button"
          aria-label="Mês anterior"
          className={cn(BOTAO, "w-7 text-base")}
          onClick={() => p.aoMudar(proximoMes(p.mes, -1))}
        >
          ‹
        </button>
        <button
          type="button"
          className={cn(BOTAO, "border border-white/25 px-3 text-xs font-medium")}
          onClick={() => p.aoMudar(p.hoje.slice(0, 7))}
        >
          Hoje
        </button>
        <button
          type="button"
          aria-label="Próximo mês"
          className={cn(BOTAO, "w-7 text-base")}
          onClick={() => p.aoMudar(proximoMes(p.mes, 1))}
        >
          ›
        </button>
      </div>
    </div>
  );
}

function Chips(p: Pick<Acoes, "aoAbrir"> & { doDia: AudienciaDaLista[] }) {
  const tituloDa = useTituloDa();
  return (
    <ul className="relative mt-0.5 space-y-0.5">
      {p.doDia.slice(0, 3).map((a) => (
        <li key={a.id}>
          <button
            type="button"
            onClick={() => p.aoAbrir(a)}
            className="block w-full truncate rounded-sm border-l-2 border-(--agenda-azul) bg-(--agenda-cartao) px-1 text-left text-[11px] text-(--agenda-cartao-texto) hover:bg-(--agenda-cartao-pairar)"
          >
            <span className="font-mono tabular-nums">{faixaDe(a)}</span> {tituloDa(a)}
          </button>
        </li>
      ))}
      {p.doDia.length > 3 && (
        <li className="px-1 text-[11px] text-(--agenda-suave)">+{p.doDia.length - 3} no dia</li>
      )}
    </ul>
  );
}

function Dia(
  p: Acoes & {
    dia: string;
    doMes: boolean;
    hoje: boolean;
    doDia: AudienciaDaLista[];
  },
) {
  const numero = Number(p.dia.slice(8));
  return (
    <div
      aria-current={p.hoje ? "date" : undefined}
      className={cn(
        "relative min-h-[92px] border-(--agenda-linha) p-1",
        p.hoje ? "bg-(--agenda-coluna-hoje)" : "bg-(--agenda-coluna)",
        !p.doMes && "opacity-45",
      )}
    >
      <button
        type="button"
        aria-label={`Nova audiência no dia ${numero}`}
        onClick={() => p.aoNovaEm(`${p.dia}T09:00`)}
        className="absolute inset-0 hover:bg-(--agenda-gelo) focus-visible:bg-(--agenda-gelo) focus-visible:outline-none"
      />
      <span
        className={cn(
          "relative inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-medium tabular-nums",
          p.hoje
            ? "bg-(--agenda-hoje) font-semibold text-(--agenda-hoje-texto)"
            : "text-(--agenda-cartao-texto)",
        )}
      >
        {numero}
      </span>
      <Chips doDia={p.doDia} aoAbrir={p.aoAbrir} />
    </div>
  );
}

function Grade(p: Acoes & { mes: string; hoje: string; itens: AudienciaDaLista[] }) {
  const doDia = porDia(p.itens);
  return (
    <div className="overflow-hidden rounded-lg border border-(--agenda-linha)">
      <div className="grid grid-cols-7 bg-(--agenda-titulo)/8">
        {SEMANA.map((d) => (
          <div
            key={d}
            className="py-1.5 text-center text-[11px] font-semibold text-(--agenda-suave) uppercase"
          >
            {d}
          </div>
        ))}
      </div>
      <div className="grid grid-cols-7 gap-px bg-(--agenda-linha)">
        {diasDaGrade(p.mes).map((dia) => (
          <Dia
            key={dia}
            dia={dia}
            doMes={dia.startsWith(p.mes)}
            hoje={dia === p.hoje}
            doDia={(doDia.get(dia) ?? []).sort((a, b) => a.dataHora.localeCompare(b.dataHora))}
            aoAbrir={p.aoAbrir}
            aoNovaEm={p.aoNovaEm}
          />
        ))}
      </div>
    </div>
  );
}

function Conteudo(p: Acoes & { mes: string; hoje: string }) {
  const lista = useAudiencias({
    de: inicioDoDia(`${p.mes}-01`),
    ate: inicioDoDia(`${proximoMes(p.mes, 1)}-01`),
  });
  if (lista.isPending) {
    return (
      <Carregando rotulo="Carregando o mês">
        <Esqueleto className="h-[520px] w-full" />
      </Carregando>
    );
  }
  if (lista.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o mês. Confira a conexão e tente de novo."
        aoTentar={() => void lista.refetch()}
      />
    );
  }
  return <Grade {...p} itens={lista.data.itens} />;
}

// spec 080, itens 2 e 3: clicar num dia abre Nova audiência às 09:00; numa audiência, a gaveta
export function VistaDoMes(p: Acoes) {
  const [hoje] = useState(() => diaDe(new Date()));
  const [mes, setMes] = useState(() => hoje.slice(0, 7));
  return (
    <div className="space-y-3">
      <Navegacao mes={mes} hoje={hoje} aoMudar={setMes} />
      <Conteudo mes={mes} hoje={hoje} {...p} />
    </div>
  );
}
