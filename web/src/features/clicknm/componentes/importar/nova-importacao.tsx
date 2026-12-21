import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  useConferirToken,
  useCriarImportacao,
  type PedidoDeImportacao,
} from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { CaixaDoCaco } from "./caixa-do-caco";
import { erroDoToken } from "./textos";

interface Props {
  aoCriar: (id: string) => void;
  aoVerAtiva: () => void;
}

// passo 1 confere o token; passo 2 escolhe o workspace e importa
export function NovaImportacao({ aoCriar, aoVerAtiva }: Props) {
  const [token, setToken] = useState("");
  const [workspace, setWorkspace] = useState("");
  const conferir = useConferirToken(token);
  const criar = useCriarImportacao(token);
  const workspaces = conferir.data;
  const rodando = ehStatus(criar.error, 409);
  const enviarToken = (e: FormEvent) => {
    e.preventDefault();
    criar.reset();
    conferir.mutate(undefined, { onSuccess: (itens) => setWorkspace(itens[0]?.id ?? "") });
  };
  const importar = (pedido: PedidoDeImportacao) =>
    criar.mutate(pedido, {
      onSuccess: (i) => aoCriar(i.id),
      // depois do envio o token sai da tela; com erro, a pessoa cola de novo
      onSettled: () => (setToken(""), conferir.reset()),
    });
  return (
    <div className="flex flex-col gap-4">
      <CampoDoToken
        token={token}
        aoMudar={setToken}
        aoEnviar={enviarToken}
        conferindo={conferir.isPending}
        erro={erroDoToken(conferir.error ?? (rodando ? null : criar.error))}
      />
      {rodando && <JaRodando aoVer={aoVerAtiva} />}
      {workspaces !== undefined && (
        <EscolhaDoWorkspace
          itens={workspaces}
          valor={workspace}
          aoMudar={setWorkspace}
          importando={criar.isPending}
          aoImportar={importar}
        />
      )}
    </div>
  );
}

interface CampoProps {
  token: string;
  aoMudar: (v: string) => void;
  aoEnviar: (e: FormEvent) => void;
  conferindo: boolean;
  erro: string | undefined;
}

function CampoDoToken(p: CampoProps) {
  return (
    <form onSubmit={p.aoEnviar} className="flex flex-col gap-2">
      <label htmlFor="token-clickup" className="text-[13px] font-medium">
        Token pessoal do ClickUp
      </label>
      <p className="text-[13px] text-muted-foreground">
        No ClickUp: Configurações → Apps → API Token (começa com pk_).
      </p>
      <div className="flex gap-2">
        <Input
          id="token-clickup"
          type="password"
          autoComplete="off"
          spellCheck={false}
          value={p.token}
          aria-invalid={p.erro !== undefined}
          onChange={(e) => p.aoMudar(e.target.value)}
          className="h-9 max-w-sm"
        />
        <Button type="submit" className="h-9" disabled={p.token.trim() === "" || p.conferindo}>
          {p.conferindo ? "Conferindo…" : "Conferir token"}
        </Button>
      </div>
      <ErroPerto texto={p.erro} />
    </form>
  );
}

interface EscolhaProps {
  itens: { id: string; nome: string; membros: number }[];
  valor: string;
  aoMudar: (id: string) => void;
  importando: boolean;
  aoImportar: (pedido: PedidoDeImportacao) => void;
}

function EscolhaDoWorkspace(p: EscolhaProps) {
  const [indexarNoCaco, setIndexarNoCaco] = useState(false);
  if (p.itens.length === 0) {
    return <p className="text-[13px] text-muted-foreground">Esse token não vê nenhum workspace.</p>;
  }
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-[13px] font-medium">Workspace do ClickUp</legend>
      {p.itens.map((w) => (
        <label key={w.id} className="flex h-8 items-center gap-2 text-[13px]">
          <input
            type="radio"
            name="workspace"
            value={w.id}
            checked={p.valor === w.id}
            onChange={() => p.aoMudar(w.id)}
          />
          <span className="flex-1">{w.nome}</span>
          <span className="text-muted-foreground tabular-nums">{w.membros} membros</span>
        </label>
      ))}
      <CaixaDoCaco id="caco-nova" marcado={indexarNoCaco} aoMudar={setIndexarNoCaco} />
      <Button
        className="h-9 self-start"
        disabled={p.valor === "" || p.importando}
        onClick={() => p.aoImportar({ workspaceId: p.valor, indexarNoCaco })}
      >
        {p.importando ? "Importando…" : "Importar"}
      </Button>
    </fieldset>
  );
}

function JaRodando({ aoVer }: { aoVer: () => void }) {
  return (
    <div role="alert" className="flex items-center gap-3 text-sm">
      <span>Já há uma importação rodando.</span>
      <Button variante="contorno" className="h-8" onClick={aoVer}>
        Acompanhar a importação
      </Button>
    </div>
  );
}
