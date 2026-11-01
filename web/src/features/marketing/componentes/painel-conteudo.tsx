import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { textoDoErro, useConteudos, useEditarConteudo } from "../api/conteudos";
import { ORDEM, SITUACOES, type Conteudo, type Situacao } from "../rotulos";
import { CartaoConteudo } from "./cartao-conteudo";
import { ConferirConteudo } from "./conferir-conteudo";
import { FormularioConteudo } from "./formulario-conteudo";

type Janela =
  | { tipo: "anotar" }
  | { tipo: "editar"; conteudo: Conteudo }
  | { tipo: "conferir"; conteudo: Conteudo }
  | null;

function Filtro(p: { atual?: Situacao; aoEscolher: (situacao?: Situacao) => void }) {
  const classe = (ativo: boolean) =>
    `rounded-md border px-2 py-1 text-xs ${ativo ? "border-canal-acento bg-canal-acento-suave font-medium" : "border-transparent text-muted-foreground"}`;
  return (
    <div role="group" aria-label="Situação" className="flex flex-wrap gap-1">
      <button
        type="button"
        className={classe(p.atual === undefined)}
        onClick={() => p.aoEscolher()}
      >
        Todas
      </button>
      {ORDEM.map((situacao) => (
        <button
          key={situacao}
          type="button"
          className={classe(p.atual === situacao)}
          aria-pressed={p.atual === situacao}
          onClick={() => p.aoEscolher(situacao)}
        >
          {SITUACOES[situacao]}
        </button>
      ))}
    </div>
  );
}

function Vazio({ filtrado }: { filtrado: boolean }) {
  if (filtrado) {
    return (
      <p className="rounded-lg border border-dashed p-4 text-sm">Nenhum conteúdo nesta situação.</p>
    );
  }
  return (
    <div className="space-y-2 rounded-lg border border-dashed p-4">
      <p className="text-sm">Nenhum conteúdo anotado ainda.</p>
      <p className="text-xs text-muted-foreground">
        Aqui ficam as publicações informativas do escritório — o vídeo explicando quem tem direito à
        aposentadoria rural, o post sobre prazo de recurso. Cada um passa por uma conferência
        registrada antes de constar como publicado.
      </p>
      <p className="text-xs text-muted-foreground">
        Anote a primeira no botão <span className="text-foreground">+</span>.
      </p>
    </div>
  );
}

function EsqueletoDaLista() {
  return (
    <Carregando rotulo="Carregando conteúdos">
      <div className="space-y-2">
        <Esqueleto className="h-16 w-full" />
        <Esqueleto className="h-16 w-full" />
      </div>
    </Carregando>
  );
}

function Paginacao(p: { pagina: number; total: number; aoPagina: (pagina: number) => void }) {
  const ultima = Math.max(1, Math.ceil(p.total / 50));
  if (p.total <= 50) return null;
  return (
    <div className="flex items-center justify-end gap-2 text-xs text-muted-foreground">
      <Button
        variante="contorno"
        className="h-7 px-2"
        disabled={p.pagina <= 1}
        onClick={() => p.aoPagina(p.pagina - 1)}
      >
        Anterior
      </Button>
      <span className="tabular-nums">
        {p.pagina} de {ultima}
      </span>
      <Button
        variante="contorno"
        className="h-7 px-2"
        disabled={p.pagina >= ultima}
        onClick={() => p.aoPagina(p.pagina + 1)}
      >
        Próxima
      </Button>
    </div>
  );
}

function Janelas(p: {
  janela: Janela;
  euId: string;
  admin: boolean;
  aoFechar: () => void;
  aoAviso: (frase: string) => void;
}) {
  if (p.janela?.tipo === "anotar" || p.janela?.tipo === "editar") {
    return (
      <FormularioConteudo
        conteudo={p.janela.tipo === "editar" ? p.janela.conteudo : undefined}
        aoFechar={p.aoFechar}
        aoGravar={p.aoAviso}
      />
    );
  }
  if (p.janela?.tipo === "conferir") {
    return (
      <ConferirConteudo
        conteudo={p.janela.conteudo}
        euId={p.euId}
        admin={p.admin}
        aoFechar={p.aoFechar}
        aoGravar={p.aoAviso}
      />
    );
  }
  return null;
}

function usePainel() {
  const [situacao, setSituacao] = useState<Situacao>();
  const [pagina, setPagina] = useState(1);
  const [janela, setJanela] = useState<Janela>(null);
  const [aviso, setAviso] = useState<string>();
  const [erroMover, setErroMover] = useState<string>();
  const lista = useConteudos({ pagina, ...(situacao === undefined ? {} : { situacao }) });
  const mover = useEditarConteudo();
  const aoMover = (id: string, para: Situacao) => {
    setErroMover(undefined);
    mover.mutate(
      { id, edicao: { situacao: para } },
      {
        onSuccess: () => setAviso(`Movido para ${SITUACOES[para]}`),
        onError: (erro) => setErroMover(textoDoErro(erro, "Não foi possível mover o conteúdo.")),
      },
    );
  };
  const escolher = (proxima?: Situacao) => {
    setSituacao(proxima);
    setPagina(1);
  };
  return {
    situacao,
    pagina,
    setPagina,
    janela,
    setJanela,
    aviso,
    setAviso,
    erroMover,
    lista,
    mover,
    aoMover,
    escolher,
  };
}

function Cartoes(p: {
  itens: Conteudo[];
  movendo: boolean;
  aoEditar: (conteudo: Conteudo) => void;
  aoConferir: (conteudo: Conteudo) => void;
  aoMover: (id: string, para: Situacao) => void;
}) {
  return (
    <div className="flex flex-col gap-2">
      {p.itens.map((conteudo) => (
        <CartaoConteudo
          key={conteudo.id}
          conteudo={conteudo}
          movendo={p.movendo}
          aoEditar={() => p.aoEditar(conteudo)}
          aoConferir={() => p.aoConferir(conteudo)}
          aoMover={(para) => p.aoMover(conteudo.id, para)}
        />
      ))}
    </div>
  );
}

function Corpo(p: ReturnType<typeof usePainel>) {
  if (p.lista.isPending) return <EsqueletoDaLista />;
  if (p.lista.isError || p.lista.data === undefined) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os conteúdos."
        aoTentar={() => void p.lista.refetch()}
      />
    );
  }
  if (p.lista.data.itens.length === 0) return <Vazio filtrado={p.situacao !== undefined} />;
  return (
    <>
      <Cartoes
        itens={p.lista.data.itens}
        movendo={p.mover.isPending}
        aoEditar={(conteudo) => p.setJanela({ tipo: "editar", conteudo })}
        aoConferir={(conteudo) => p.setJanela({ tipo: "conferir", conteudo })}
        aoMover={p.aoMover}
      />
      <Paginacao pagina={p.pagina} total={p.lista.data.total} aoPagina={p.setPagina} />
    </>
  );
}

export function PainelConteudo(p: { euId: string; admin: boolean }) {
  const estado = usePainel();
  return (
    <section className="space-y-3 rounded-lg border bg-card p-4">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="text-sm font-semibold">Conteúdo</h2>
        <span className="text-xs text-muted-foreground">
          o que o escritório publica para informar
        </span>
        <Button
          className="ml-auto h-9 w-9 rounded-full px-0"
          aria-label="Anotar conteúdo"
          onClick={() => estado.setJanela({ tipo: "anotar" })}
        >
          +
        </Button>
      </div>
      <Filtro atual={estado.situacao} aoEscolher={estado.escolher} />
      {estado.aviso !== undefined && (
        <p role="status" className="text-sm text-emerald-700 dark:text-emerald-400">
          {estado.aviso}
        </p>
      )}
      {estado.erroMover !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {estado.erroMover}
        </p>
      )}
      <Corpo {...estado} />
      <Janelas
        janela={estado.janela}
        euId={p.euId}
        admin={p.admin}
        aoFechar={() => estado.setJanela(null)}
        aoAviso={estado.setAviso}
      />
    </section>
  );
}
