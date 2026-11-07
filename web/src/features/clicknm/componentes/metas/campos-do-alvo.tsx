import { useArvore } from "../../api/arvore";
import { useTarefasDaLista } from "../../api/tarefas";
import type { Espaco } from "../../api/tipos";
import { ErroPerto } from "../erro-perto";
import { EscolhaMultipla } from "../escolha-multipla";
import { CAMPO, Campo } from "./partes";

export interface ValoresDoAlvo {
  nome: string;
  inicio: string;
  alvo: string;
  unidade: string;
  // tarefas: "lista" conta a lista inteira; "tarefas" conta só as escolhidas
  modo: "lista" | "tarefas";
  listaId: string;
  tarefaIds: string[];
}

export interface PartesDoAlvo {
  v: ValoresDoAlvo;
  mudar: (parte: Partial<ValoresDoAlvo>) => void;
  doCampo: (campo: string) => string | undefined;
}

// número e moeda: início, alvo e unidade (na moeda, o código ISO)
export function CamposNumericos(p: PartesDoAlvo & { moeda: boolean }) {
  const numero = (campo: "inicio" | "alvo", rotulo: string, nome: string) => (
    <Campo rotulo={rotulo} erro={p.doCampo(campo)}>
      <input
        aria-label={nome}
        inputMode="decimal"
        value={p.v[campo]}
        onChange={(e) => p.mudar({ [campo]: e.target.value })}
        aria-invalid={p.doCampo(campo) !== undefined}
        className={`${CAMPO} w-32 text-right tabular-nums`}
      />
    </Campo>
  );
  return (
    <div className="flex flex-wrap gap-3">
      {numero("inicio", "Início", "Valor inicial")}
      {numero("alvo", "Alvo", "Valor do alvo")}
      <Campo rotulo={p.moeda ? "Moeda (código)" : "Unidade"} erro={p.doCampo("unidade")}>
        <input
          aria-label="Unidade do alvo"
          value={p.v.unidade}
          maxLength={20}
          placeholder={p.moeda ? "BRL" : "processos"}
          onChange={(e) => p.mudar({ unidade: e.target.value })}
          className={`${CAMPO} w-32`}
        />
      </Campo>
    </div>
  );
}

function listasDe(espacos: Espaco[]) {
  return espacos.flatMap((e) =>
    [...e.listas, ...e.pastas.flatMap((x) => x.listas)].map((l) => ({
      id: l.id,
      nome: `${e.nome} / ${l.nome}`,
    })),
  );
}

// tarefas: uma lista da árvore inteira, ou tarefas escolhidas de uma lista
export function CamposDeTarefas(p: PartesDoAlvo) {
  const arvore = useArvore();
  const listas = listasDe(arvore.data ?? []);
  return (
    <div className="flex flex-col gap-3">
      <div className="flex gap-4 text-texto-2">
        <Modo {...p} modo="lista" rotulo="Todas as tarefas de uma lista" />
        <Modo {...p} modo="tarefas" rotulo="Tarefas escolhidas" />
      </div>
      <Campo rotulo="Lista" erro={p.doCampo("listaId")}>
        <select
          aria-label="Lista do alvo"
          value={p.v.listaId}
          onChange={(e) => p.mudar({ listaId: e.target.value })}
          className={`${CAMPO} w-72`}
        >
          <option value="">Escolher lista</option>
          {listas.map((l) => (
            <option key={l.id} value={l.id}>
              {l.nome}
            </option>
          ))}
        </select>
      </Campo>
      {p.v.modo === "tarefas" && p.v.listaId !== "" && <TarefasDaLista {...p} />}
      {p.v.modo === "tarefas" && <ErroPerto texto={p.doCampo("tarefaIds")} />}
    </div>
  );
}

const PRIMEIRA_PAGINA = { incluirFechadas: true, pagina: 1 };

function TarefasDaLista(p: PartesDoAlvo) {
  const lista = useTarefasDaLista(p.v.listaId, PRIMEIRA_PAGINA);
  if (lista.isError) return <ErroPerto texto="Não foi possível carregar as tarefas da lista." />;
  if (lista.isPending) return <p className="text-muted-foreground">Carregando tarefas…</p>;
  const daLista = lista.data.tarefas.map((t) => ({ id: t.id, nome: t.descricao }));
  const fora = p.v.tarefaIds
    .filter((id) => !daLista.some((t) => t.id === id))
    .map((id) => ({ id, nome: "Tarefa de outra lista ou página" }));
  return (
    <EscolhaMultipla
      rotulo="Tarefas do alvo"
      opcoes={[...fora, ...daLista]}
      escolhidos={p.v.tarefaIds}
      vazio="Escolher tarefas"
      aoMudar={(tarefaIds) => p.mudar({ tarefaIds })}
    />
  );
}

function Modo(p: PartesDoAlvo & { modo: ValoresDoAlvo["modo"]; rotulo: string }) {
  return (
    <label className="flex items-center gap-1.5">
      <input
        type="radio"
        name="modo-do-alvo"
        checked={p.v.modo === p.modo}
        onChange={() => p.mudar({ modo: p.modo })}
      />
      {p.rotulo}
    </label>
  );
}
