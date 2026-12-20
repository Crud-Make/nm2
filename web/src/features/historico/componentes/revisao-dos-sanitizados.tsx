import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useRegistrosEmRevisao,
  useRevisar,
  type DecisaoDaRevisao as Decisao,
  type SituacaoDaRevisao,
} from "../api/revisao";
import { usePaginas } from "../paginas";
import { MAXIMO_DA_REVISAO } from "../revisao";
import { DecisaoDaRevisao } from "./decisao-da-revisao";
import { Filtro } from "./filtro";
import { NavegacaoDePaginas } from "./navegacao-de-paginas";
import { TabelaDeRevisao } from "./tabela-de-revisao";

export const AVISO_DO_ORIGINAL =
  "O conteúdo original nunca é exibido; você vê só a cópia mascarada. Liberar tira o registro da revisão e ele passa a valer as outras permissões.";

const FILTROS: { valor: SituacaoDaRevisao | undefined; texto: string }[] = [
  { valor: "a_revisar", texto: "A revisar" },
  { valor: "revisados", texto: "Revisados" },
  { valor: "todos", texto: "Todos" },
];

const VAZIO: Record<SituacaoDaRevisao, string> = {
  a_revisar: "Nenhum registro sanitizado espera revisão",
  revisados: "Nenhum registro revisado ainda",
  todos: "Nenhum campo foi mascarado nesta fotografia",
};

function useRevisaoDaFotografia(id: string) {
  const [situacao, setSituacao] = useState<SituacaoDaRevisao>("a_revisar");
  const [selecao, setSelecao] = useState<ReadonlySet<string>>(new Set());
  const paginas = usePaginas();
  const lista = useRegistrosEmRevisao(id, situacao, paginas.cursor);
  const revisar = useRevisar(id);
  const filtrar = (s: SituacaoDaRevisao | undefined) => {
    setSituacao(s ?? "a_revisar");
    setSelecao(new Set());
    paginas.reiniciar();
  };
  // a seleção sai depois de gravar ou de um 409 (a lista vai ser recarregada); nos outros erros fica
  const enviar = (decisao: Decisao, motivo: string) => {
    const versaoPermissoes = lista.data?.versaoPermissoes;
    if (versaoPermissoes === undefined) return;
    revisar.mutate(
      { idsExternos: [...selecao], decisao, motivo, versaoPermissoes },
      { onSettled: (_r, e) => (e === null || e.status === 409) && setSelecao(new Set()) },
    );
  };
  return { situacao, filtrar, selecao, setSelecao, paginas, lista, revisar, enviar };
}

export function RevisaoDosSanitizados({ id }: { id: string }) {
  const { situacao, filtrar, selecao, setSelecao, paginas, lista, revisar, enviar } =
    useRevisaoDaFotografia(id);
  return (
    <div className="space-y-3">
      <p className="text-sm">{AVISO_DO_ORIGINAL}</p>
      <Filtro rotulo="Filtrar a revisão" opcoes={FILTROS} valor={situacao} aoEscolher={filtrar} />
      <Conteudo
        lista={lista}
        paginas={paginas}
        selecao={selecao}
        aoSelecionar={setSelecao}
        vazio={VAZIO[situacao]}
      />
      <Selecao
        quantos={selecao.size}
        aoLimpar={() => setSelecao(new Set())}
        enviando={revisar.isPending}
        aoEnviar={enviar}
      />
      <Retorno
        revisar={revisar}
        aoRecarregar={() => void lista.refetch().then(() => revisar.reset())}
      />
    </div>
  );
}

interface PropsDoConteudo {
  lista: ReturnType<typeof useRegistrosEmRevisao>;
  paginas: ReturnType<typeof usePaginas>;
  selecao: ReadonlySet<string>;
  aoSelecionar: (s: ReadonlySet<string>) => void;
  vazio: string;
}

function Conteudo({ lista, paginas, selecao, aoSelecionar, vazio }: PropsDoConteudo) {
  if (lista.isPending)
    return (
      <Carregando rotulo="Lendo os registros sanitizados">
        <Esqueleto className="h-40 w-full" />
      </Carregando>
    );
  if (lista.isError)
    return <EstadoErro mensagem={lista.error.message} aoTentar={() => void lista.refetch()} />;
  if (lista.data.itens.length === 0) return <EstadoVazio titulo={vazio} />;
  return (
    <>
      <TabelaDeRevisao
        itens={lista.data.itens}
        selecao={selecao}
        aoSelecionar={aoSelecionar}
        maximo={MAXIMO_DA_REVISAO}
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
  aoEnviar: (decisao: Decisao, motivo: string) => void;
}

function Selecao({ quantos, aoLimpar, enviando, aoEnviar }: PropsDaSelecao) {
  if (quantos === 0) return null;
  return (
    <>
      <div className="flex items-center gap-2 text-sm">
        <span className="tabular-nums">
          {quantos} de até {MAXIMO_DA_REVISAO} selecionado(s)
        </span>
        <Button variante="fantasma" className="h-8" onClick={aoLimpar}>
          Limpar seleção
        </Button>
      </div>
      <DecisaoDaRevisao quantos={quantos} enviando={enviando} aoEnviar={aoEnviar} />
    </>
  );
}

function Retorno(props: { revisar: ReturnType<typeof useRevisar>; aoRecarregar: () => void }) {
  const { revisar } = props;
  if (revisar.isSuccess)
    return (
      <p role="status" className="text-sm">
        {revisar.data.revisados} registro(s) revisados.
      </p>
    );
  if (!revisar.isError) return null;
  return (
    <div role="alert" className="flex flex-wrap items-center gap-2 text-sm text-destructive">
      {revisar.error.message}
      {revisar.error.status === 409 && (
        <Button variante="contorno" className="h-8" onClick={props.aoRecarregar}>
          Recarregar
        </Button>
      )}
    </div>
  );
}
