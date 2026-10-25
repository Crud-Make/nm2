import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useAlterarAutomacao, useCriarAutomacao, type Automacao } from "../api/automacoes";
import { entradaDe, errosDoServidor, rascunhoDe, temErro, validar, type Erros } from "../regra";
import { ErroDoCampo } from "./campo";
import { EditorDeAcoes } from "./editor-acoes";
import { EditorDeCondicoes } from "./editor-condicoes";
import { EditorDoGatilho } from "./editor-gatilho";

export function NovaRegra({ aoFechar }: { aoFechar: (criada: boolean) => void }) {
  const criar = useCriarAutomacao();
  return (
    <Editor
      rotulo="Nova regra"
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
  ocupado: boolean;
  erro: Error | null;
  aoSalvar: (e: ReturnType<typeof entradaDe>) => void;
  aoFechar: () => void;
}

// erro local (validação) vence o do servidor; salvar de novo limpa os dois
function useRascunho(p: Props) {
  const [rascunho, setRascunho] = useState(() => rascunhoDe(p.regra));
  const [locais, setLocais] = useState<Erros>();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const achados = validar(rascunho);
    if (temErro(achados)) return setLocais(achados);
    setLocais(undefined);
    p.aoSalvar(entradaDe(rascunho));
  };
  return {
    rascunho,
    erros: locais ?? errosDoServidor(p.erro, rascunho),
    mudar: (m: Partial<typeof rascunho>) => setRascunho({ ...rascunho, ...m }),
    enviar,
  };
}

function Editor(p: Props) {
  const { rascunho, erros, mudar, enviar } = useRascunho(p);
  return (
    <form onSubmit={enviar} aria-label={p.rotulo} className="max-w-3xl space-y-6 border-y py-4">
      <Nome valor={rascunho.nome} erro={erros.nome} aoMudar={(nome) => mudar({ nome })} />
      <EditorDoGatilho rascunho={rascunho} erro={erros.prazo} aoMudar={mudar} />
      <EditorDeCondicoes
        gatilho={rascunho.gatilho}
        condicoes={rascunho.condicoes}
        erros={erros.condicoes}
        erroGeral={erros.condicao}
        aoMudar={(condicoes) => mudar({ condicoes })}
      />
      <EditorDeAcoes
        acoes={rascunho.acoes}
        erros={erros.acoes}
        semAcao={erros.semAcao}
        aoMudar={(acoes) => mudar({ acoes })}
      />
      <ErroDoCampo id="regra-erro">{erros.geral}</ErroDoCampo>
      <div className="flex gap-2">
        <Button type="submit" disabled={p.ocupado}>
          Salvar regra
        </Button>
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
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
