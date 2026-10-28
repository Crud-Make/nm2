import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMovimentacao } from "../api/movimentacoes";
import { formatarCnj, horario } from "../formatacao";
import { LeituraEPrazo } from "./leitura";
import { LigarACliente } from "./ligar-a-cliente";

export function DetalheDaMovimentacao({ id }: { id?: string }) {
  if (id === undefined) return <EstadoVazio titulo="Escolha uma movimentação" />;
  return <Detalhe key={id} id={id} />;
}

function Detalhe({ id }: { id: string }) {
  const consulta = useMovimentacao(id);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando movimentação">
        <div className="space-y-3 p-6">
          <Esqueleto className="h-5 w-2/5" />
          <Esqueleto className="h-4 w-3/5" />
          <Esqueleto className="h-32 w-full" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível abrir esta movimentação."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const m = consulta.data;
  return (
    <article className="flex h-full flex-col gap-4 overflow-y-auto p-6">
      <header className="space-y-1">
        <h2 className="text-lg font-semibold tabular-nums">{formatarCnj(m.numeroCnj)}</h2>
        {m.assunto !== undefined && <p className="text-sm">{m.assunto}</p>}
        <p className="text-xs text-muted-foreground">
          {m.origem === "manual" ? "Lançada pela equipe" : m.remetente} ·{" "}
          <time dateTime={m.recebidoEm}>{horario(m.recebidoEm)}</time>
        </p>
      </header>
      <LigarACliente processoId={m.processoId} cliente={m.cliente} />
      <LeituraEPrazo leitura={m.leitura} prazo={m.prazo} />
      <p className="text-sm whitespace-pre-wrap">{m.texto}</p>
    </article>
  );
}
