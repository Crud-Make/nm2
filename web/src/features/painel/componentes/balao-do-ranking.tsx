import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { AvatarDaPessoa } from "@/ui/avatar-da-pessoa";

import type { PeriodoDoRanking, PessoaDoRanking, RankingDaSemana } from "../api/ranking";
import { diaCurto } from "../formatacao";
import { anel, MEDALHA, pontos } from "./podio";

const MES = new Intl.DateTimeFormat("pt-BR", { month: "long", year: "numeric", timeZone: "UTC" });

export function textoDoPeriodo(ranking: RankingDaSemana, periodo: PeriodoDoRanking): string {
  if (periodo === "semana") return `${diaCurto(ranking.inicio)} a ${diaCurto(ranking.fim)}`;
  const [ano, mes] = ranking.inicio.split("-").map(Number);
  if (ano === undefined || mes === undefined) return ranking.inicio;
  const texto = MES.format(new Date(Date.UTC(ano, mes - 1, 15)));
  return texto.charAt(0).toUpperCase() + texto.slice(1);
}

// fecha com Esc (devolvendo o foco ao pódio) e com clique fora
export function useBalao() {
  const caixa = useRef<HTMLDivElement>(null);
  const botao = useRef<HTMLButtonElement>(null);
  const [aberto, setAberto] = useState(false);
  useEffect(() => {
    if (!aberto) return;
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key !== "Escape") return;
      setAberto(false);
      botao.current?.focus();
    };
    const aoFora = (evento: PointerEvent) => {
      if (evento.target instanceof Node && !caixa.current?.contains(evento.target))
        setAberto(false);
    };
    document.addEventListener("keydown", aoTeclar);
    document.addEventListener("pointerdown", aoFora);
    return () => {
      document.removeEventListener("keydown", aoTeclar);
      document.removeEventListener("pointerdown", aoFora);
    };
  }, [aberto]);
  return { caixa, botao, aberto, alternar: () => setAberto((a) => !a) };
}

function Linha({ pessoa, posicao }: { pessoa: PessoaDoRanking; posicao: number }) {
  const cor = MEDALHA[posicao - 1];
  return (
    <li className="flex items-center gap-2.5 py-1.5">
      <span
        className={cn(
          "w-5 text-right text-xs tabular-nums",
          cor ? "font-semibold" : "text-muted-foreground",
        )}
      >
        {posicao}º
      </span>
      <span className="relative shrink-0">
        <AvatarDaPessoa
          nome={pessoa.nome}
          fotoUrl={pessoa.fotoUrl}
          avatar={pessoa.avatar}
          tamanho={28}
          decorativo
          className="block"
          classeDasIniciais="text-[10px]"
        />
        {cor && <span className="absolute inset-0 rounded-full" style={anel(cor)} />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{pessoa.nome}</span>
        <span className="block text-[11px] text-muted-foreground tabular-nums">
          {`${pessoa.tarefasConcluidas} ${pessoa.tarefasConcluidas === 1 ? "tarefa" : "tarefas"} · ${pessoa.pecasFinalizadas} ${pessoa.pecasFinalizadas === 1 ? "peça" : "peças"}`}
        </span>
      </span>
      <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-semibold tabular-nums">
        {pontos(pessoa.total)}
      </span>
    </li>
  );
}

interface Props {
  ranking: RankingDaSemana;
  periodo: PeriodoDoRanking;
}

export function BalaoDoRanking({ ranking, periodo }: Props) {
  const titulo = periodo === "semana" ? "Destaques da semana" : "Destaques do mês";
  return (
    <div
      role="dialog"
      aria-label={titulo}
      className="absolute top-full right-0 z-50 mt-2 w-[300px] rounded-xl border bg-card p-3 text-foreground shadow-flutuante"
    >
      <div className="flex items-baseline justify-between gap-2 border-b pb-2">
        <p className="text-sm font-semibold text-[#001b7f] [[data-tema=escuro]_&]:text-[#9dd5fa]">
          {titulo}
        </p>
        <p className="text-[11px] text-muted-foreground tabular-nums">
          {textoDoPeriodo(ranking, periodo)}
        </p>
      </div>
      {ranking.pessoas.length === 0 ? (
        <p className="py-3 text-sm text-muted-foreground">Ninguém pontuou ainda</p>
      ) : (
        <ol className="max-h-72 divide-y overflow-y-auto">
          {ranking.pessoas.map((p, i) => (
            <Linha key={p.usuarioId} pessoa={p} posicao={i + 1} />
          ))}
        </ol>
      )}
      <p className="border-t pt-2 text-[11px] text-muted-foreground">
        Pontos = tarefas concluídas + peças finalizadas.
      </p>
    </div>
  );
}
