import { useState, type FormEvent } from "react";

import { ErroDaApi, ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { AvisoDeFalha, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useEquipeDaMeta,
  useMetas,
  useSalvarMeta,
  type CorpoDaMeta,
  type MetaFinanceira,
} from "../api/metas";
import type { Periodo } from "../api/painel";
import { dinheiro } from "../formatacao";
import { inicioDoPeriodo, nomeDoPeriodo, proximoPeriodo } from "../periodos";
import { hoje } from "../semana";
import { ExcluirMeta } from "./excluir-meta";
import { Escolha, Janela } from "./janela";
import {
  centavosDe,
  ListaDeTarefasDaMeta,
  type LinhaDaTarefa,
  type Pessoa,
} from "./lista-de-tarefas-da-meta";

function mensagem(erro: unknown): string {
  if (ehStatus(erro, 403)) return "Só o administrador define a meta.";
  if (erro instanceof ErroDaApi && erro.status === 422 && erro.titulo !== undefined)
    return erro.titulo;
  return "Não foi possível salvar a meta. Tente de novo.";
}

function linhasDe(meta: MetaFinanceira | undefined): LinhaDaTarefa[] {
  return (meta?.tarefas ?? []).map((t) => ({
    chave: t.id,
    id: t.id,
    responsavelId: t.responsavel?.id ?? "",
    descricao: t.descricao,
    centavos: t.valorEsperadoCentavos,
  }));
}

interface Rascunho {
  alvo: number;
  observacao: string;
  linhas: LinhaDaTarefa[];
}

function corpoDe(periodo: Periodo, inicio: string, r: Rascunho): CorpoDaMeta {
  const obs = r.observacao.trim();
  return {
    periodo,
    inicio,
    valorAlvoCentavos: r.alvo,
    observacao: obs === "" ? null : obs,
    tarefas: r.linhas
      .filter((l) => l.descricao.trim() !== "")
      .map((l) => ({
        id: l.id ?? null,
        responsavelId: l.responsavelId === "" ? null : l.responsavelId,
        descricao: l.descricao.trim(),
        valorEsperadoCentavos: l.centavos,
      })),
  };
}

function Valores({ r, mudar }: { r: Rascunho; mudar: (parte: Partial<Rascunho>) => void }) {
  const soma = r.linhas.reduce((s, l) => s + (l.centavos ?? 0), 0);
  return (
    <>
      <label className="flex flex-col gap-1 text-xs">
        Valor da meta
        <Input
          inputMode="numeric"
          className="tabular-nums"
          value={r.alvo === 0 ? "" : dinheiro(r.alvo)}
          placeholder="R$ 30.000,00"
          onChange={(e) => mudar({ alvo: centavosDe(e.target.value) })}
        />
      </label>
      <label className="flex flex-col gap-1 text-xs">
        Recado para a equipe (opcional)
        <Input
          maxLength={2000}
          value={r.observacao}
          placeholder="Ex.: foco nos atrasados antes de tudo"
          onChange={(e) => mudar({ observacao: e.target.value })}
        />
      </label>
      {r.alvo > 0 && soma > 0 && (
        <p className="text-xs text-muted-foreground tabular-nums">
          As tarefas somam {dinheiro(soma)}, {Math.round((soma * 100) / r.alvo)}% da meta
        </p>
      )}
    </>
  );
}

function Rodape(p: {
  idExistente: string | undefined;
  erro: unknown;
  podeSalvar: boolean;
  salvando: boolean;
  aoFechar: () => void;
}) {
  return (
    <>
      {p.erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {mensagem(p.erro)}
        </p>
      )}
      <div className="flex flex-wrap items-center gap-2">
        {p.idExistente !== undefined && <ExcluirMeta id={p.idExistente} aoFechar={p.aoFechar} />}
        <div className="ml-auto flex gap-2">
          <Button variante="contorno" onClick={p.aoFechar}>
            Cancelar
          </Button>
          <Button type="submit" disabled={!p.podeSalvar}>
            {p.salvando ? "Salvando…" : "Salvar meta"}
          </Button>
        </div>
      </div>
    </>
  );
}

function Formulario(p: {
  periodo: Periodo;
  inicio: string;
  existente: MetaFinanceira | undefined;
  equipe: readonly Pessoa[];
  aoFechar: () => void;
}) {
  const [chave] = useState(() => crypto.randomUUID());
  const [r, setR] = useState<Rascunho>(() => ({
    alvo: p.existente?.valorAlvoCentavos ?? 0,
    observacao: p.existente?.observacao ?? "",
    linhas: linhasDe(p.existente),
  }));
  const salvar = useSalvarMeta();
  const mudar = (parte: Partial<Rascunho>) => setR((x) => ({ ...x, ...parte }));
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    salvar.mutate({ chave, corpo: corpoDe(p.periodo, p.inicio, r) }, { onSuccess: p.aoFechar });
  };
  return (
    <form onSubmit={enviar} className="flex flex-col gap-4">
      <Valores r={r} mudar={mudar} />
      <ListaDeTarefasDaMeta
        linhas={r.linhas}
        equipe={p.equipe}
        aoMudar={(linhas) => mudar({ linhas })}
      />
      <Rodape
        idExistente={p.existente?.id}
        erro={salvar.isError ? salvar.error : null}
        podeSalvar={r.alvo > 0 && !salvar.isPending}
        salvando={salvar.isPending}
        aoFechar={p.aoFechar}
      />
    </form>
  );
}

function Corpo({
  periodo,
  inicio,
  aoFechar,
}: {
  periodo: Periodo;
  inicio: string;
  aoFechar: () => void;
}) {
  const metas = useMetas(periodo);
  const equipe = useEquipeDaMeta(true);
  if (metas.isPending || equipe.isPending) return <Esqueleto className="h-40 w-full" />;
  if (metas.isLoadingError || equipe.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar a meta e a equipe."
        aoTentar={() => void Promise.all([metas.refetch(), equipe.refetch()])}
      />
    );
  }
  const existente = metas.data.find((m) => m.inicio === inicio);
  return (
    <>
      <AvisoDeFalha consulta={metas.isRefetchError ? metas : equipe} />
      <Formulario
        key={`${periodo}-${inicio}-${existente?.id ?? "nova"}`}
        periodo={periodo}
        inicio={inicio}
        existente={existente}
        equipe={equipe.data}
        aoFechar={aoFechar}
      />
    </>
  );
}

type Quando = "atual" | "proximo";

function opcoesDoQuando(
  periodo: Periodo,
  atual: string,
  proximo: string,
): { valor: Quando; rotulo: string }[] {
  const mensal = periodo === "mensal";
  return [
    {
      valor: "atual",
      rotulo: `${mensal ? "Este mês" : "Esta semana"} (${nomeDoPeriodo(periodo, atual)})`,
    },
    {
      valor: "proximo",
      rotulo: `${mensal ? "Próximo mês" : "Próxima semana"} (${nomeDoPeriodo(periodo, proximo)})`,
    },
  ];
}

const TIPOS: readonly { valor: Periodo; rotulo: string }[] = [
  { valor: "mensal", rotulo: "Mensal" },
  { valor: "semanal", rotulo: "Semanal" },
];

// só o administrador abre: valor, recado e a divisão do trabalho do período (spec 038, itens 18 e 19)
export function DefinirMeta({
  periodoInicial,
  aoFechar,
}: {
  periodoInicial: Periodo;
  aoFechar: () => void;
}) {
  const [periodo, setPeriodo] = useState<Periodo>(periodoInicial);
  const [qual, setQual] = useState<Quando>("atual");
  const dia = hoje();
  const atual = inicioDoPeriodo(periodo, dia);
  const proximo = proximoPeriodo(periodo, dia);
  return (
    <Janela
      titulo="Meta e tarefas da equipe"
      idTitulo="titulo-definir-meta"
      largura="max-w-2xl"
      aviso="A equipe vê a meta e marca a própria tarefa como feita."
      aoFechar={aoFechar}
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <Escolha rotulo="Tipo de meta" valor={periodo} aoMudar={setPeriodo} opcoes={TIPOS} />
        <Escolha
          rotulo="Para quando"
          valor={qual}
          aoMudar={setQual}
          opcoes={opcoesDoQuando(periodo, atual, proximo)}
        />
      </div>
      <Corpo periodo={periodo} inicio={qual === "atual" ? atual : proximo} aoFechar={aoFechar} />
    </Janela>
  );
}
