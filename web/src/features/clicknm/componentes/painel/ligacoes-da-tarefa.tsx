import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useLigacoes, type TipoDeLigacao } from "../../api/ligacoes";
import { useTarefasDaLista } from "../../api/tarefas";
import type { TarefaCompleta, TarefaNaLista } from "../../api/tipos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

const TITULO: Record<TipoDeLigacao, string> = {
  esperaPor: "Espera por",
  bloqueia: "Bloqueia",
  relacionada: "Relacionadas",
};
const TIPOS: readonly TipoDeLigacao[] = ["esperaPor", "bloqueia", "relacionada"];

interface Props {
  tarefa: TarefaCompleta;
  aoAbrirTarefa: (id: string) => void;
}

function ligadas(tarefa: TarefaCompleta, tipo: TipoDeLigacao) {
  if (tipo === "esperaPor") return tarefa.esperaPor;
  if (tipo === "bloqueia") return tarefa.bloqueia;
  return tarefa.relacionadas;
}

function mensagemDaLigacao(erro: Error | null) {
  if (ehStatus(erro, 422))
    return "Essa dependência fecharia um ciclo: uma tarefa ficaria esperando por ela mesma.";
  return mensagemDoErro(erro);
}

export function LigacoesDaTarefa({ tarefa, aoAbrirTarefa }: Props) {
  const ligacoes = useLigacoes(tarefa.id);
  return (
    <section aria-label="Dependências e relações" className="flex flex-col gap-3">
      <h3 className="text-xs font-semibold text-texto-2">Dependências e relações</h3>
      {TIPOS.map((tipo) => (
        <Grupo
          key={tipo}
          tipo={tipo}
          tarefas={ligadas(tarefa, tipo)}
          aoAbrir={aoAbrirTarefa}
          aoTirar={(outraId) => ligacoes.desligar.mutate({ tipo, outraId })}
        />
      ))}
      <ErroPerto texto={mensagemDaLigacao(ligacoes.ligar.error ?? ligacoes.desligar.error)} />
      <NovaLigacao
        tarefa={tarefa}
        aoLigar={(tipo, outraId) => ligacoes.ligar.mutate({ tipo, outraId })}
      />
    </section>
  );
}

interface GrupoProps {
  tipo: TipoDeLigacao;
  tarefas: TarefaNaLista[];
  aoAbrir: (id: string) => void;
  aoTirar: (id: string) => void;
}

function Grupo({ tipo, tarefas, aoAbrir, aoTirar }: GrupoProps) {
  if (tarefas.length === 0) return null;
  return (
    <div role="group" aria-label={TITULO[tipo]} className="flex flex-col gap-1 text-[13px]">
      <span className="text-xs text-muted-foreground">{TITULO[tipo]}</span>
      <ul className="rounded-lg border">
        {tarefas.map((t) => (
          <li key={t.id} className="flex h-9 items-center gap-2 border-b px-3 last:border-b-0">
            <button
              type="button"
              className="min-w-0 flex-1 truncate text-left hover:underline"
              onClick={() => aoAbrir(t.id)}
            >
              {t.descricao}
            </button>
            <button
              type="button"
              aria-label={`Tirar ${t.descricao} de ${TITULO[tipo]}`}
              className="text-xs text-muted-foreground hover:text-foreground"
              onClick={() => aoTirar(t.id)}
            >
              Tirar
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}

const SEM_FILTRO = { incluirFechadas: false, pagina: 1 };

// as tarefas abertas da mesma lista: o contrato não tem busca de tarefa por nome
function NovaLigacao({
  tarefa,
  aoLigar,
}: {
  tarefa: TarefaCompleta;
  aoLigar: (tipo: TipoDeLigacao, id: string) => void;
}) {
  const [tipo, setTipo] = useState<TipoDeLigacao>("esperaPor");
  const [outraId, setOutraId] = useState("");
  const lista = useTarefasDaLista(tarefa.listaId ?? "", SEM_FILTRO);
  const ja = new Set(TIPOS.flatMap((t) => ligadas(tarefa, t).map((x) => x.id)));
  const opcoes = (lista.data?.tarefas ?? []).filter((t) => t.id !== tarefa.id && !ja.has(t.id));
  const ligar = () => {
    if (outraId === "") return;
    aoLigar(tipo, outraId);
    setOutraId("");
  };
  return (
    <div className="flex flex-wrap gap-2 text-[13px]">
      <TipoDaLigacao tipo={tipo} aoMudar={setTipo} />
      <select
        aria-label="Tarefa a ligar"
        value={outraId}
        onChange={(e) => setOutraId(e.target.value)}
        className="h-8 min-w-0 flex-1 rounded-md border border-input bg-card px-2"
      >
        <option value="">{lista.isPending ? "Carregando tarefas…" : "Escolha a tarefa"}</option>
        {opcoes.map((t) => (
          <option key={t.id} value={t.id}>
            {t.descricao}
          </option>
        ))}
      </select>
      <Button variante="contorno" className="h-8" disabled={outraId === ""} onClick={ligar}>
        Ligar tarefa
      </Button>
    </div>
  );
}

function TipoDaLigacao(p: { tipo: TipoDeLigacao; aoMudar: (t: TipoDeLigacao) => void }) {
  return (
    <select
      aria-label="Tipo de ligação"
      value={p.tipo}
      onChange={(e) => p.aoMudar(TIPOS.find((t) => t === e.target.value) ?? "esperaPor")}
      className="h-8 rounded-md border border-input bg-card px-2"
    >
      {TIPOS.map((t) => (
        <option key={t} value={t}>
          {t === "relacionada" ? "Relacionada a" : TITULO[t]}
        </option>
      ))}
    </select>
  );
}
