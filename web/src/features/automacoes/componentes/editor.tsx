import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useAlterarAutomacao, useCriarAutomacao, type Automacao } from "../api/automacoes";
import { gatilhosDo, useCatalogo, type Catalogo } from "../api/catalogo";
import { comAlvo, comEscopo, entradaDe, rascunhoDe, type Alvo, type Rascunho } from "../regra";
import { errosDoServidor, temErro, validar, type Erros } from "../validacao";
import { ErroDoCampo } from "./campo";
import { EditorDeAcoes } from "./editor-acoes";
import { EditorDeCondicoes } from "./editor-condicoes";
import { EditorDoEscopo } from "./editor-escopo";
import { EditorDoGatilho } from "./editor-gatilho";
import { EscolhaDoAlvo } from "./escolha-do-alvo";

export function NovaRegra({ alvo, aoFechar }: { alvo: Alvo; aoFechar: (criada: boolean) => void }) {
  const criar = useCriarAutomacao();
  return (
    <Editor
      rotulo="Nova regra"
      alvo={alvo}
      ocupado={criar.isPending}
      erro={criar.error}
      aoSalvar={(e) => criar.mutate(e, { onSuccess: () => aoFechar(true) })}
      aoFechar={() => aoFechar(false)}
    />
  );
}

export function EdicaoDaRegra({ regra, aoFechar }: { regra: Automacao; aoFechar: () => void }) {
  const alterar = useAlterarAutomacao(regra.id);
  return (
    <Editor
      rotulo={`Editar ${regra.nome}`}
      regra={regra}
      ocupado={alterar.isPending}
      erro={alterar.error}
      aoSalvar={(e) => alterar.mutate(e, { onSuccess: aoFechar })}
      aoFechar={aoFechar}
    />
  );
}

interface Props {
  rotulo: string;
  regra?: Automacao;
  // só na regra nova: o alvo não muda depois de salvo
  alvo?: Alvo;
  ocupado: boolean;
  erro: Error | null;
  aoSalvar: (e: ReturnType<typeof entradaDe>) => void;
  aoFechar: () => void;
}

function Editor(p: Props) {
  const catalogo = useCatalogo();
  if (catalogo.isPending) {
    return (
      <Carregando rotulo="Lendo o que a regra pode fazer">
        <Esqueleto className="h-64 w-full max-w-3xl" />
      </Carregando>
    );
  }
  if (catalogo.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os gatilhos e as ações. Tente de novo."
        aoTentar={() => void catalogo.refetch()}
      />
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={catalogo} />
      <Formulario {...p} catalogo={catalogo.data} />
    </>
  );
}

// erro local (validação) vence o do servidor; salvar de novo limpa os dois
function useRascunho(p: Props & { catalogo: Catalogo }) {
  const [rascunho, setRascunho] = useState(() => rascunhoDe(p.regra, p.alvo));
  const [locais, setLocais] = useState<Erros>();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const achados = validar(rascunho, p.catalogo);
    if (temErro(achados)) return setLocais(achados);
    setLocais(undefined);
    p.aoSalvar(entradaDe(rascunho));
  };
  const trocarAlvo = (alvo: Alvo) => {
    const gatilho = gatilhosDo(p.catalogo, alvo)[0]?.chave;
    if (gatilho !== undefined) setRascunho(comAlvo(rascunho, alvo, gatilho));
  };
  return {
    rascunho,
    erros: locais ?? errosDoServidor(p.erro, rascunho),
    mudar: (m: Partial<Rascunho>) => setRascunho({ ...rascunho, ...m }),
    trocarAlvo,
    enviar,
  };
}

function Formulario(p: Props & { catalogo: Catalogo }) {
  const { rascunho: r, erros, mudar, trocarAlvo, enviar } = useRascunho(p);
  const { catalogo } = p;
  return (
    <form onSubmit={enviar} aria-label={p.rotulo} className="max-w-3xl space-y-6 border-y py-4">
      {p.regra === undefined && <EscolhaDoAlvo valor={r.alvo} aoMudar={trocarAlvo} />}
      <Nome valor={r.nome} erro={erros.nome} aoMudar={(nome) => mudar({ nome })} />
      {r.alvo === "tarefa" && (
        <EditorDoEscopo
          escopo={r.escopo}
          fontes={catalogo.fontes}
          erro={erros.escopo}
          aoMudar={(escopo) => mudar(comEscopo(r, escopo, catalogo))}
        />
      )}
      <EditorDoGatilho catalogo={catalogo} rascunho={r} erro={erros.prazo} aoMudar={mudar} />
      <EditorDeCondicoes
        catalogo={catalogo}
        rascunho={r}
        erros={erros.condicoes}
        erroGeral={erros.condicao}
        aoMudar={(itens) => mudar({ itens })}
      />
      <EditorDeAcoes
        {...{ catalogo, alvo: r.alvo, escopo: r.escopo, acoes: r.acoes }}
        erros={erros.acoes}
        semAcao={erros.semAcao}
        aoMudar={(acoes) => mudar({ acoes })}
      />
      <ErroDoCampo id="regra-erro">{erros.geral}</ErroDoCampo>
      <Botoes ocupado={p.ocupado} aoFechar={p.aoFechar} />
    </form>
  );
}

function Botoes({ ocupado, aoFechar }: Pick<Props, "ocupado" | "aoFechar">) {
  return (
    <div className="flex gap-2">
      <Button type="submit" disabled={ocupado}>
        Salvar regra
      </Button>
      <Button variante="fantasma" onClick={aoFechar}>
        Cancelar
      </Button>
    </div>
  );
}

function Nome({
  valor,
  erro,
  aoMudar,
}: {
  valor: string;
  erro?: string;
  aoMudar: (v: string) => void;
}) {
  return (
    <div className="max-w-md space-y-1.5">
      <Label htmlFor="regra-nome">Nome</Label>
      <Input
        id="regra-nome"
        value={valor}
        maxLength={80}
        placeholder="Cobrar quem sumiu há 48 h"
        aria-invalid={erro !== undefined}
        onChange={(e) => aoMudar(e.target.value)}
      />
      <ErroDoCampo id="regra-nome-erro">{erro}</ErroDoCampo>
    </div>
  );
}
