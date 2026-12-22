import { cn } from "cn";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useRankingDaSemana, type PessoaDoRanking } from "../api/ranking";
import { diaCurto } from "../formatacao";
import { Quadro, VAZIO } from "./quadro";

const DESTAQUE = 3;
const NUM = "px-2 py-2 text-right text-sm tabular-nums";

function Linha({ pessoa, posicao }: { pessoa: PessoaDoRanking; posicao: number }) {
  const topo = posicao <= DESTAQUE;
  return (
    <tr className={cn("border-b last:border-b-0", topo && "ranking-topo")}>
      <td className="py-2 pr-2 pl-3">
        <span
          className={cn(
            "grid size-6 place-items-center rounded-full text-xs font-semibold tabular-nums",
            topo ? "ranking-posicao-topo" : "text-muted-foreground",
          )}
        >
          {posicao}
        </span>
      </td>
      <td className={cn("max-w-0 truncate px-2 py-2 text-sm", topo && "font-medium")}>
        {pessoa.nome}
      </td>
      <td className={NUM}>{pessoa.tarefasConcluidas}</td>
      <td className={NUM}>{pessoa.pecasFinalizadas}</td>
      <td className={cn(NUM, "pr-3 font-semibold")}>{pessoa.total}</td>
    </tr>
  );
}

function Tabela({ pessoas }: { pessoas: readonly PessoaDoRanking[] }) {
  return (
    <table className="w-full table-fixed border-collapse">
      <thead>
        <tr className="border-b text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
          <th scope="col" className="w-9 py-2 pl-3 text-left font-semibold sm:w-11">
            Pos.
          </th>
          <th scope="col" className="px-2 py-2 text-left font-semibold">
            Pessoa
          </th>
          <th scope="col" className="w-14 px-2 py-2 text-right font-semibold sm:w-[4.5rem]">
            Tarefas
          </th>
          <th scope="col" className="w-14 px-2 py-2 text-right font-semibold sm:w-[4.5rem]">
            Peças
          </th>
          <th scope="col" className="w-14 py-2 pr-3 pl-2 text-right font-semibold sm:w-16">
            Total
          </th>
        </tr>
      </thead>
      <tbody>
        {pessoas.map((p, i) => (
          <Linha key={p.usuarioId} pessoa={p} posicao={i + 1} />
        ))}
      </tbody>
    </table>
  );
}

function Conteudo() {
  const consulta = useRankingDaSemana();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando o ranking da semana">
        <div className="space-y-2">
          <Esqueleto className="h-8" />
          <Esqueleto className="h-8" />
          <Esqueleto className="h-8" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar o ranking da semana."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.pessoas.length === 0) {
    return <p className={VAZIO}>Ninguém concluiu nada nesta semana ainda</p>;
  }
  return (
    <div className="-mx-3">
      <Tabela pessoas={consulta.data.pessoas} />
    </div>
  );
}

export function periodoDaSemana(inicio: string, fim: string): string {
  return `seg ${diaCurto(inicio)} – dom ${diaCurto(fim)}`;
}

export function RankingDaSemana() {
  const consulta = useRankingDaSemana();
  return (
    <Quadro
      titulo="Ranking da semana"
      detalhe={
        consulta.data === undefined
          ? "Segunda a domingo"
          : periodoDaSemana(consulta.data.inicio, consulta.data.fim)
      }
      rodape={
        <p className="text-xs text-muted-foreground">
          Tarefas concluídas e peças finalizadas na semana, por pessoa.
        </p>
      }
    >
      <Conteudo />
    </Quadro>
  );
}
