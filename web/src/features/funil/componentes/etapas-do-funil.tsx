import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useApagarEtapa,
  useCriarEtapa,
  useEditarEtapa,
  useEtapas,
  useOrdenarEtapas,
  type Etapa,
} from "../api/etapas";

// mesmas cores do PipelineSettings do NM ONE
const CORES = [
  "#6b7280",
  "#3b82f6",
  "#f59e0b",
  "#ef4444",
  "#10b981",
  "#8b5cf6",
  "#ec4899",
  "#f97316",
  "#06b6d4",
  "#84cc16",
];

function textoDoErro(erro: unknown): string {
  if (ehStatus(erro, 422)) return "Esta etapa é fixa e não pode ser apagada";
  return "Não foi possível salvar: tente de novo";
}

export function EtapasDoFunil({ aoFechar }: { aoFechar: () => void }) {
  const etapas = useEtapas();
  const [erro, setErro] = useState<string | null>(null);
  const aoFalhar = (e: unknown) => setErro(textoDoErro(e));
  return (
    <section
      aria-label="Etapas do funil"
      className="flex flex-col gap-3 rounded-lg border bg-card p-4"
    >
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold">Etapas do funil</h2>
        <Button variante="fantasma" onClick={aoFechar}>
          Fechar
        </Button>
      </div>
      {etapas.isPending && <p className="text-sm text-muted-foreground">Carregando etapas...</p>}
      {etapas.isError && (
        <EstadoErro
          mensagem="Não foi possível carregar as etapas."
          aoTentar={() => void etapas.refetch()}
        />
      )}
      {etapas.data !== undefined && (
        <Lista etapas={[...etapas.data].sort((a, b) => a.ordem - b.ordem)} aoFalhar={aoFalhar} />
      )}
      {etapas.data?.length === 0 && (
        <p className="text-sm text-muted-foreground">Nenhuma etapa ainda.</p>
      )}
      <NovaEtapa aoFalhar={aoFalhar} />
      {erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
    </section>
  );
}

function Lista({ etapas, aoFalhar }: { etapas: Etapa[]; aoFalhar: (e: unknown) => void }) {
  const ordenar = useOrdenarEtapas();
  const trocar = (i: number, j: number) => {
    const ids = etapas.map((e) => e.id);
    [ids[i], ids[j]] = [ids[j] ?? "", ids[i] ?? ""];
    ordenar.mutate(ids, { onError: aoFalhar });
  };
  return (
    <ul className="flex flex-col gap-2">
      {etapas.map((etapa, i) => (
        <LinhaDaEtapa
          key={etapa.id}
          etapa={etapa}
          outras={etapas.filter((e) => e.id !== etapa.id)}
          aoSubir={i > 0 && !ordenar.isPending ? () => trocar(i, i - 1) : undefined}
          aoDescer={
            i < etapas.length - 1 && !ordenar.isPending ? () => trocar(i, i + 1) : undefined
          }
          aoFalhar={aoFalhar}
        />
      ))}
    </ul>
  );
}

function Cores({
  valor,
  aoEscolher,
}: {
  valor: string | undefined;
  aoEscolher: (c: string) => void;
}) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {CORES.map((c) => (
        <button
          key={c}
          type="button"
          aria-label={`Cor ${c}`}
          aria-pressed={valor === c}
          onClick={() => aoEscolher(c)}
          className={`h-5 w-5 rounded-full border-2 ${valor === c ? "border-foreground" : "border-transparent"}`}
          style={{ backgroundColor: c }}
        />
      ))}
    </div>
  );
}

function NovaEtapa({ aoFalhar }: { aoFalhar: (e: unknown) => void }) {
  const criar = useCriarEtapa();
  const [nome, setNome] = useState("");
  const [cor, setCor] = useState(CORES[1]);
  const salvar = () => {
    const limpo = nome.trim();
    if (limpo === "") return;
    criar.mutate({ nome: limpo, cor }, { onSuccess: () => setNome(""), onError: aoFalhar });
  };
  return (
    <form
      className="flex flex-col gap-2 border-t pt-3"
      onSubmit={(e) => {
        e.preventDefault();
        salvar();
      }}
    >
      <div className="flex gap-2">
        <Input
          aria-label="Nome da nova etapa"
          placeholder="Nova etapa"
          maxLength={40}
          value={nome}
          onChange={(e) => setNome(e.target.value)}
        />
        <Button type="submit" disabled={criar.isPending || nome.trim() === ""}>
          Adicionar
        </Button>
      </div>
      <Cores valor={cor} aoEscolher={setCor} />
    </form>
  );
}

interface LinhaProps {
  etapa: Etapa;
  outras: Etapa[];
  aoSubir: (() => void) | undefined;
  aoDescer: (() => void) | undefined;
  aoFalhar: (e: unknown) => void;
}

function LinhaDaEtapa({ etapa, outras, aoSubir, aoDescer, aoFalhar }: LinhaProps) {
  const [editando, setEditando] = useState(false);
  const [apagando, setApagando] = useState(false);
  if (editando)
    return <EdicaoDaEtapa etapa={etapa} aoFechar={() => setEditando(false)} aoFalhar={aoFalhar} />;
  return (
    <li className="flex flex-col gap-2 rounded-lg border p-2">
      <div className="flex items-center gap-2">
        <span
          className="h-3 w-3 shrink-0 rounded-full"
          style={{ backgroundColor: etapa.cor ?? CORES[0] }}
        />
        <span className="flex-1 text-sm">{etapa.nome}</span>
        {etapa.fixa && <span className="text-xs text-muted-foreground">fixa</span>}
        <Button
          variante="fantasma"
          aria-label="Subir"
          disabled={aoSubir === undefined}
          onClick={aoSubir}
        >
          ↑
        </Button>
        <Button
          variante="fantasma"
          aria-label="Descer"
          disabled={aoDescer === undefined}
          onClick={aoDescer}
        >
          ↓
        </Button>
        <Button variante="fantasma" onClick={() => setEditando(true)}>
          Editar
        </Button>
        {!etapa.fixa && (
          <Button variante="fantasma" onClick={() => setApagando(true)}>
            Apagar
          </Button>
        )}
      </div>
      {apagando && (
        <ApagarEtapa
          etapa={etapa}
          outras={outras}
          aoFechar={() => setApagando(false)}
          aoFalhar={aoFalhar}
        />
      )}
    </li>
  );
}

function EdicaoDaEtapa(p: { etapa: Etapa; aoFechar: () => void; aoFalhar: (e: unknown) => void }) {
  const editar = useEditarEtapa();
  const [nome, setNome] = useState(p.etapa.nome);
  const [cor, setCor] = useState(p.etapa.cor);
  const salvar = () =>
    editar.mutate(
      { id: p.etapa.id, nome: nome.trim(), cor },
      { onSuccess: p.aoFechar, onError: p.aoFalhar },
    );
  return (
    <li className="flex flex-col gap-2 rounded-lg border p-2">
      <Input
        aria-label="Nome da etapa"
        maxLength={40}
        value={nome}
        onChange={(e) => setNome(e.target.value)}
      />
      <Cores valor={cor} aoEscolher={setCor} />
      <div className="flex gap-2">
        <Button disabled={editar.isPending || nome.trim() === ""} onClick={salvar}>
          Salvar
        </Button>
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
      </div>
    </li>
  );
}

// 409 = a etapa tem contatos: pede a etapa destino e tenta de novo
function ApagarEtapa(p: {
  etapa: Etapa;
  outras: Etapa[];
  aoFechar: () => void;
  aoFalhar: (e: unknown) => void;
}) {
  const apagar = useApagarEtapa();
  const [temContatos, setTemContatos] = useState(false);
  const [destino, setDestino] = useState(p.outras[0]?.id ?? "");
  const confirmar = () =>
    apagar.mutate(
      { id: p.etapa.id, moverPara: temContatos ? destino : undefined },
      {
        onSuccess: p.aoFechar,
        onError: (e) => (ehStatus(e, 409) ? setTemContatos(true) : p.aoFalhar(e)),
      },
    );
  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      {temContatos ? (
        <label className="flex items-center gap-2">
          Há contatos nesta etapa. Mover para
          <select
            className="h-9 rounded-lg border bg-card px-2"
            value={destino}
            onChange={(e) => setDestino(e.target.value)}
          >
            {p.outras.map((e) => (
              <option key={e.id} value={e.id}>
                {e.nome}
              </option>
            ))}
          </select>
        </label>
      ) : (
        <span>Apagar a etapa {p.etapa.nome}?</span>
      )}
      <Button disabled={apagar.isPending || (temContatos && destino === "")} onClick={confirmar}>
        Apagar
      </Button>
      <Button variante="fantasma" onClick={p.aoFechar}>
        Cancelar
      </Button>
    </div>
  );
}
