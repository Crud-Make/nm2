import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useCriarImportacao,
  useEspacosDoClickUp,
  useWorkspacesDoClickUp,
  type Workspace,
} from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { CaixaDoCaco } from "./caixa-do-caco";
import { EscolhaDosEspacos } from "./escolha-dos-espacos";
import { erroDoCadastrado } from "./textos";

interface Props {
  // muda quando o token é trocado: o que foi listado vale só para o token que listou
  versao: string;
  aoCriar: (id: string) => void;
  aoVerAtiva: () => void;
}

// escolhe o workspace, marca os espaços e pede a contagem; gravar é só depois da prévia
export function NovaImportacao(p: Props) {
  const workspaces = useWorkspacesDoClickUp(p.versao);
  const erro = erroDoCadastrado(workspaces.error, "Não foi possível ler o ClickUp.");
  if (erro !== undefined && !workspaces.isFetching) {
    return <EstadoErro mensagem={erro} aoTentar={() => void workspaces.refetch()} />;
  }
  if (workspaces.data === undefined) {
    return (
      <Carregando rotulo="Carregando os workspaces">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  return <Escolha {...p} workspaces={workspaces.data} />;
}

function Escolha({ versao, workspaces, aoCriar, aoVerAtiva }: Props & { workspaces: Workspace[] }) {
  const [workspace, setWorkspace] = useState(workspaces[0]?.id ?? "");
  const [marcados, setMarcados] = useState<string[]>([]);
  const [indexarNoCaco, setIndexarNoCaco] = useState(false);
  const espacos = useEspacosDoClickUp(versao, workspace);
  const criar = useCriarImportacao();
  const contar = () =>
    criar.mutate(
      { workspaceId: workspace, espacoIds: marcados, indexarNoCaco },
      { onSuccess: (i) => aoCriar(i.id) },
    );
  const abrir = (id: string) => {
    setWorkspace(id);
    setMarcados([]);
  };
  return (
    <div className="flex flex-col gap-4">
      <EscolhaDoWorkspace itens={workspaces} valor={workspace} aoMudar={abrir} />
      {workspace !== "" && (
        <CaixaDoCaco id="caco-nova" marcado={indexarNoCaco} aoMudar={setIndexarNoCaco} />
      )}
      {workspace !== "" && (
        <EscolhaDosEspacos
          consulta={espacos}
          marcados={marcados}
          aoMarcar={setMarcados}
          aoTentar={() => void espacos.refetch()}
          criando={criar.isPending}
          aoContar={contar}
        />
      )}
      <ErroAoCriar erro={criar.error} aoVerAtiva={aoVerAtiva} />
    </div>
  );
}

function ErroAoCriar({ erro, aoVerAtiva }: { erro: Error | null; aoVerAtiva: () => void }) {
  if (!ehStatus(erro, 409)) {
    return (
      <ErroPerto
        texto={erroDoCadastrado(erro, "Não foi possível começar a contagem. Tente de novo.")}
      />
    );
  }
  return (
    <div role="alert" className="flex flex-wrap items-center gap-3 text-sm">
      <span>Já há uma importação rodando.</span>
      <Button variante="contorno" onClick={aoVerAtiva}>
        Acompanhar a importação
      </Button>
    </div>
  );
}

interface EscolhaProps {
  itens: Workspace[];
  valor: string;
  aoMudar: (id: string) => void;
}

function EscolhaDoWorkspace(p: EscolhaProps) {
  if (p.itens.length === 0) {
    return (
      <p className="text-[13px] text-muted-foreground">
        O token cadastrado não vê nenhum workspace.
      </p>
    );
  }
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-[13px] font-medium">Workspace do ClickUp</legend>
      {p.itens.map((w) => (
        <label key={w.id} className="flex min-h-8 items-center gap-2 text-[13px]">
          <input
            type="radio"
            name="workspace"
            value={w.id}
            checked={p.valor === w.id}
            onChange={() => p.aoMudar(w.id)}
          />
          <span className="min-w-0 flex-1 break-words">{w.nome}</span>
          <span className="text-muted-foreground tabular-nums">{w.membros} membros</span>
        </label>
      ))}
    </fieldset>
  );
}
