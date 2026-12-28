import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMovimentacao } from "../api/movimentacoes";
import { formatarCnj, horario } from "../formatacao";
import { LeituraEPrazo } from "./leitura";
import { LigarACliente } from "./ligar-a-cliente";

// o endereço da peça, como o enderecoDaPeca do NM ONE; quem navega é a rota
export interface PecaDaMovimentacao {
  movimentacao: string;
  processo: string;
  cliente?: string;
  assunto?: string;
  numero: string;
}

interface Props {
  id?: string;
  aoFazerPeca?: (peca: PecaDaMovimentacao) => void;
}

export function DetalheDaMovimentacao({ id, aoFazerPeca }: Props) {
  if (id === undefined) return <EstadoVazio titulo="Escolha uma movimentação" />;
  return <Detalhe key={id} id={id} aoFazerPeca={aoFazerPeca} />;
}

function Detalhe({ id, aoFazerPeca }: Props & { id: string }) {
  const consulta = useMovimentacao(id);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando movimentação">
        <div className="space-y-3 p-4">
          <Esqueleto className="h-5 w-2/5" />
          <Esqueleto className="h-4 w-3/5" />
          <Esqueleto className="h-32 w-full" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível abrir esta movimentação."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const m = consulta.data;
  return (
    <article className="flex h-full flex-col gap-3 overflow-y-auto p-4">
      <AvisoDeFalha consulta={consulta} />
      <Cabecalho m={m} aoFazerPeca={aoFazerPeca} />
      <LigarACliente processoId={m.processoId} cliente={m.cliente} />
      <LeituraEPrazo leitura={m.leitura} prazo={m.prazo} />
      <p className="text-sm whitespace-pre-wrap">{m.texto}</p>
    </article>
  );
}

type Movimentacao = components["schemas"]["Movimentacao"];

function FazerPeca({
  m,
  aoFazerPeca,
}: {
  m: Movimentacao;
  aoFazerPeca: (p: PecaDaMovimentacao) => void;
}) {
  const peca = {
    movimentacao: m.id,
    processo: m.processoId,
    cliente: m.cliente?.id,
    assunto: m.assunto,
    numero: formatarCnj(m.numeroCnj),
  };
  return (
    <Button
      className="h-8 text-xs"
      title="Começar a manifestação na Produção Jurídica"
      onClick={() => aoFazerPeca(peca)}
    >
      Fazer peça
    </Button>
  );
}

function Cabecalho({ m, aoFazerPeca }: { m: Movimentacao; aoFazerPeca: Props["aoFazerPeca"] }) {
  return (
    <header className="space-y-1">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <h2 className="text-base font-semibold tabular-nums">{formatarCnj(m.numeroCnj)}</h2>
        {aoFazerPeca && <FazerPeca m={m} aoFazerPeca={aoFazerPeca} />}
      </div>
      {m.assunto !== undefined && <p className="text-sm">{m.assunto}</p>}
      <p className="text-xs text-muted-foreground">
        {m.origem === "manual" ? "Lançada pela equipe" : m.remetente} ·{" "}
        <time dateTime={m.recebidoEm}>{horario(m.recebidoEm)}</time>
      </p>
    </header>
  );
}
