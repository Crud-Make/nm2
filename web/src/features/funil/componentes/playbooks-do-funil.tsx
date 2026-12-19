import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useLimparPlaybook,
  usePlaybooks,
  useSalvarPlaybook,
  type Playbook,
} from "../api/playbooks";

// playbook por etapa: o agente segue objetivo, dicas e tópicos proibidos ao atender
export function PlaybooksDoFunil({ aoFechar }: { aoFechar: () => void }) {
  const playbooks = usePlaybooks();
  return (
    <section aria-label="Playbooks" className="flex flex-col gap-3 rounded-lg border bg-card p-4">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold">Playbooks por etapa</h2>
        <Button variante="fantasma" onClick={aoFechar}>
          Fechar
        </Button>
      </div>
      {playbooks.isPending && (
        <p className="text-sm text-muted-foreground">Carregando playbooks...</p>
      )}
      {playbooks.isError && (
        <EstadoErro
          mensagem="Não foi possível carregar os playbooks."
          aoTentar={() => void playbooks.refetch()}
        />
      )}
      {playbooks.data?.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Crie etapas no funil para definir playbooks.
        </p>
      )}
      <ul className="flex flex-col gap-2">
        {playbooks.data?.map((p) => (
          <Etapa key={p.etapaId} playbook={p} />
        ))}
      </ul>
    </section>
  );
}

function Etapa({ playbook }: { playbook: Playbook }) {
  const [aberto, setAberto] = useState(false);
  const vazio =
    playbook.objetivo === "" && playbook.dicas === "" && playbook.topicosProibidos.length === 0;
  return (
    <li className="rounded-md border">
      <button
        type="button"
        className="flex w-full items-center justify-between px-3 py-2 text-left text-sm"
        aria-expanded={aberto}
        onClick={() => setAberto(!aberto)}
      >
        <span className="font-medium">{playbook.etapaNome}</span>
        <span className="text-xs text-muted-foreground">
          {vazio ? "Sem playbook" : playbook.objetivo || "Definido"}
        </span>
      </button>
      {aberto && <Editor playbook={playbook} vazio={vazio} />}
    </li>
  );
}

function Editor({ playbook, vazio }: { playbook: Playbook; vazio: boolean }) {
  const [objetivo, setObjetivo] = useState(playbook.objetivo);
  const [dicas, setDicas] = useState(playbook.dicas);
  const [topicos, setTopicos] = useState(playbook.topicosProibidos);
  const [novo, setNovo] = useState("");
  const salvar = useSalvarPlaybook();
  const limpar = useLimparPlaybook();
  const ocupado = salvar.isPending || limpar.isPending;
  const erro = salvar.isError || limpar.isError;
  const incluir = () => {
    const t = novo.trim().slice(0, 200);
    if (t !== "" && topicos.length < 50 && !topicos.includes(t)) setTopicos([...topicos, t]);
    setNovo("");
  };
  return (
    <form
      className="flex flex-col gap-3 border-t px-3 py-3"
      onSubmit={(e) => {
        e.preventDefault();
        salvar.mutate({
          etapaId: playbook.etapaId,
          objetivo: objetivo.trim(),
          dicas: dicas.trim(),
          topicosProibidos: topicos,
        });
      }}
    >
      <label className="flex flex-col gap-1 text-xs font-medium">
        Objetivo da etapa
        <Input
          value={objetivo}
          maxLength={1000}
          onChange={(e) => setObjetivo(e.target.value)}
          placeholder="Ex: agendar a consulta inicial"
        />
      </label>
      <label className="flex flex-col gap-1 text-xs font-medium">
        Dicas ao comercial
        <textarea
          value={dicas}
          maxLength={8000}
          rows={4}
          onChange={(e) => setDicas(e.target.value)}
          className="rounded-md border bg-background px-3 py-2 text-sm font-normal"
        />
      </label>
      <div className="flex flex-col gap-1">
        <span className="text-xs font-medium text-destructive">Tópicos proibidos</span>
        <ul className="flex flex-wrap gap-1">
          {topicos.map((t) => (
            <li key={t} className="flex items-center gap-1 rounded border px-2 py-0.5 text-xs">
              {t}
              <button
                type="button"
                aria-label={`Remover ${t}`}
                onClick={() => setTopicos(topicos.filter((x) => x !== t))}
              >
                ×
              </button>
            </li>
          ))}
        </ul>
        <div className="flex gap-2">
          <Input
            value={novo}
            maxLength={200}
            onChange={(e) => setNovo(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                incluir();
              }
            }}
            placeholder="Ex: não prometer resultado da ação"
          />
          <Button variante="contorno" onClick={incluir} disabled={novo.trim() === ""}>
            Incluir
          </Button>
        </div>
      </div>
      <div className="flex items-center gap-2">
        <Button type="submit" disabled={ocupado}>
          {salvar.isPending ? "Salvando..." : "Salvar"}
        </Button>
        {!vazio && (
          <Button
            variante="fantasma"
            disabled={ocupado}
            onClick={() => limpar.mutate(playbook.etapaId)}
          >
            Limpar
          </Button>
        )}
        {salvar.isSuccess && !ocupado && (
          <span className="text-xs text-muted-foreground">Salvo</span>
        )}
        {erro && (
          <span role="alert" className="text-xs text-destructive">
            Não foi possível salvar: tente de novo
          </span>
        )}
      </div>
    </form>
  );
}
