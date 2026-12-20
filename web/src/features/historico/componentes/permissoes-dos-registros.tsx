import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePermissoes, useSalvarPermissoes, type Lote } from "../api/permissoes";
import type { Situacao } from "../api/tipos";
import { usePaginas } from "../paginas";
import { Filtro } from "./filtro";
import { HistoricoDePermissoes } from "./historico-de-permissoes";
import { NavegacaoDePaginas } from "./navegacao-de-paginas";
import { PainelDePermissao } from "./painel-de-permissao";
import { TabelaDePermissoes } from "./tabela-de-permissoes";

export const MAXIMO_DO_LOTE = 600;

const FILTROS: { valor: Situacao | undefined; texto: string }[] = [
  { valor: undefined, texto: "Todos" },
  { valor: "a_revisar", texto: "A revisar" },
  { valor: "restrito", texto: "Só admin" },
  { valor: "liberado", texto: "Visíveis à equipe" },
];

const AVISO = "Registro com alguma dimensão não identificada fica visível só para administradores.";

type Dimensoes = Omit<Lote, "idsExternos" | "versaoPermissoes">;

export function PermissoesDosRegistros({ id }: { id: string }) {
  const [registro, setRegistro] = useState<string>();
  return (
    <div className="space-y-3">
      <Registros id={id} aoVerHistorico={setRegistro} />
      <HistoricoDePermissoes id={id} registro={registro} aoFiltrar={setRegistro} />
    </div>
  );
}

function Registros({ id, aoVerHistorico }: { id: string; aoVerHistorico: (r: string) => void }) {
  const [situacao, setSituacao] = useState<Situacao>();
  const [selecao, setSelecao] = useState<ReadonlySet<string>>(new Set());
  const paginas = usePaginas();
  const lista = usePermissoes(id, situacao, paginas.cursor);
  const salvar = useSalvarPermissoes(id);
  const filtrar = (s: Situacao | undefined) => {
    setSituacao(s);
    paginas.reiniciar();
  };
  const enviar = (dimensoes: Dimensoes) => {
    const versaoPermissoes = lista.data?.versaoPermissoes;
    if (versaoPermissoes === undefined) return;
    const lote = { ...dimensoes, idsExternos: [...selecao], versaoPermissoes };
    salvar.mutate(lote, { onSuccess: () => setSelecao(new Set()) });
  };
  return (
    <div className="space-y-3">
      <p className="text-sm text-muted-foreground">{AVISO}</p>
      <Filtro
        rotulo="Filtrar por situação"
        opcoes={FILTROS}
        valor={situacao}
        aoEscolher={filtrar}
      />
      <Conteudo {...{ lista, paginas, selecao, aoVerHistorico }} aoSelecionar={setSelecao} />
      <Selecao
        quantos={selecao.size}
        aoLimpar={() => setSelecao(new Set())}
        enviando={salvar.isPending}
        aoEnviar={enviar}
      />
      <Retorno
        salvar={salvar}
        aoRecarregar={() => void lista.refetch().then(() => salvar.reset())}
      />
    </div>
  );
}

interface PropsDoConteudo {
  lista: ReturnType<typeof usePermissoes>;
  paginas: ReturnType<typeof usePaginas>;
  selecao: ReadonlySet<string>;
  aoSelecionar: (s: ReadonlySet<string>) => void;
  aoVerHistorico: (idExterno: string) => void;
}

function Conteudo({ lista, paginas, selecao, aoSelecionar, aoVerHistorico }: PropsDoConteudo) {
  return lista.isPending ? (
    <Carregando rotulo="Lendo as permissões">
      <Esqueleto className="h-40 w-full" />
    </Carregando>
  ) : lista.isError ? (
    <EstadoErro mensagem={lista.error.message} aoTentar={() => void lista.refetch()} />
  ) : lista.data.itens.length === 0 ? (
    <EstadoVazio titulo="Nenhum registro nesta situação" />
  ) : (
    <>
      <TabelaDePermissoes
        itens={lista.data.itens}
        selecao={selecao}
        aoSelecionar={aoSelecionar}
        maximo={MAXIMO_DO_LOTE}
        aoVerHistorico={aoVerHistorico}
      />
      <NavegacaoDePaginas
        paginas={paginas}
        proximo={lista.data.proximoCursor}
        carregando={lista.isFetching}
      />
    </>
  );
}

interface PropsDaSelecao {
  quantos: number;
  aoLimpar: () => void;
  enviando: boolean;
  aoEnviar: (d: Dimensoes) => void;
}

function Selecao({ quantos, aoLimpar, enviando, aoEnviar }: PropsDaSelecao) {
  if (quantos === 0) return null;
  return (
    <>
      <div className="flex items-center gap-2 text-sm">
        <span className="tabular-nums">
          {quantos} de até {MAXIMO_DO_LOTE} selecionado(s)
        </span>
        <Button variante="fantasma" className="h-8" onClick={aoLimpar}>
          Limpar seleção
        </Button>
      </div>
      <PainelDePermissao quantos={quantos} enviando={enviando} aoEnviar={aoEnviar} />
    </>
  );
}

function Retorno({
  salvar,
  aoRecarregar,
}: {
  salvar: ReturnType<typeof useSalvarPermissoes>;
  aoRecarregar: () => void;
}) {
  if (salvar.isSuccess)
    return (
      <p role="status" className="text-sm">
        {salvar.data.atualizados} registro(s) atualizados.
      </p>
    );
  if (!salvar.isError) return null;
  return (
    <div role="alert" className="flex flex-wrap items-center gap-2 text-sm text-destructive">
      {salvar.error.message}
      {salvar.error.status === 409 && (
        <Button variante="contorno" className="h-8" onClick={aoRecarregar}>
          Recarregar permissões
        </Button>
      )}
    </div>
  );
}
