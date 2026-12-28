import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useConferirToken, useCriarImportacao, useEspacosDoClickUp } from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { EscolhaDosEspacos } from "./escolha-dos-espacos";
import { erroDaEscolha, erroDoToken } from "./textos";

const NAO_COMECOU = "Não foi possível começar a importação. Cole o token e tente de novo.";

interface Props {
  aoCriar: (id: string) => void;
  aoVerAtiva: () => void;
}

// confere o token, escolhe o workspace, marca os espaços e importa
export function NovaImportacao({ aoCriar, aoVerAtiva }: Props) {
  const n = useNovaImportacao(aoCriar);
  return (
    <div className="flex flex-col gap-4">
      <CampoDoToken
        token={n.token}
        aoMudar={n.mudarToken}
        aoEnviar={n.enviarToken}
        conferindo={n.conferir.isPending}
        erro={n.erro}
      />
      {n.rodando && <JaRodando aoVer={aoVerAtiva} />}
      {n.conferir.data !== undefined && (
        <EscolhaDoWorkspace
          itens={n.conferir.data}
          valor={n.workspace}
          aoMudar={n.abrirWorkspace}
        />
      )}
      {n.conferir.data !== undefined && n.workspace !== "" && (
        <EscolhaDosEspacos
          consulta={n.espacos}
          marcados={n.marcados}
          aoMarcar={n.setMarcados}
          aoTentar={() => n.abrirWorkspace(n.workspace)}
          importando={n.criar.isPending}
          aoImportar={n.importar}
        />
      )}
    </div>
  );
}

function useNovaImportacao(aoCriar: Props["aoCriar"]) {
  const [token, setToken] = useState("");
  const escolha = useEscolha(token);
  const { workspace, marcados, espacos, abrirWorkspace } = escolha;
  const conferir = useConferirToken(token);
  const criar = useCriarImportacao(token);
  // o que foi listado vale só para o token que listou
  const mudarToken = (v: string) => {
    setToken(v);
    conferir.reset();
    espacos.reset();
  };
  const enviarToken = (e: FormEvent) => {
    e.preventDefault();
    criar.reset();
    conferir.mutate(undefined, { onSuccess: (itens) => abrirWorkspace(itens[0]?.id ?? "") });
  };
  const importar = () =>
    criar.mutate(
      { workspaceId: workspace, espacoIds: marcados },
      {
        onSuccess: (i) => aoCriar(i.id),
        // depois do envio o token sai da tela; com erro, a pessoa cola de novo
        onSettled: () => mudarToken(""),
      },
    );
  const rodando = ehStatus(criar.error, 409);
  const erro =
    erroDoToken(conferir.error) ?? (rodando ? undefined : erroDaEscolha(criar.error, NAO_COMECOU));
  return { ...escolha, token, conferir, criar, rodando, erro, mudarToken, enviarToken, importar };
}

// abrir um workspace carrega os espaços dele e limpa o que estava marcado
function useEscolha(token: string) {
  const [workspace, setWorkspace] = useState("");
  const [marcados, setMarcados] = useState<string[]>([]);
  const espacos = useEspacosDoClickUp(token);
  const abrirWorkspace = (id: string) => {
    setWorkspace(id);
    setMarcados([]);
    if (id !== "") espacos.mutate(id);
  };
  return { workspace, marcados, setMarcados, espacos, abrirWorkspace };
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
}

function EscolhaDoWorkspace(p: EscolhaProps) {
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
