import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useApagarLancamento,
  useEditarLancamento,
  useLancamentos,
  type Lancamento,
} from "../../api/tempo";
import { formatarData } from "../../datas";
import { formatarDuracao } from "../../tempo";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { FormularioDeTempo, type DadosDoTempo } from "./formulario-de-tempo";

interface Props {
  tarefaId: string;
  euId: string | undefined;
  gestor: boolean;
}

// mais novos primeiro, com o cronômetro correndo no topo (contrato)
export function Lancamentos(p: Props) {
  const lista = useLancamentos(p.tarefaId);
  if (lista.isPending) {
    return (
      <Carregando rotulo="Carregando os lançamentos">
        <Esqueleto className="h-16" />
      </Carregando>
    );
  }
  if (lista.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os lançamentos."
        aoTentar={() => void lista.refetch()}
      />
    );
  }
  if (lista.data.length === 0) {
    return <p className="text-[13px] text-muted-foreground">Nenhum tempo lançado nesta tarefa.</p>;
  }
  return (
    <>
      <AvisoDeFalha consulta={lista} />
      <ul aria-label="Lançamentos" className="flex flex-col divide-y">
        {lista.data.map((l) => (
          <Item key={l.id} l={l} pode={p.gestor || l.usuario.id === p.euId} />
        ))}
      </ul>
    </>
  );
}

// editar e apagar: o dono, o gestor ou o admin; o cronômetro ativo só se para
function Item({ l, pode }: { l: Lancamento; pode: boolean }) {
  const [editando, setEditando] = useState(false);
  const correndo = l.duracaoSeg === undefined;
  if (editando) return <EmEdicao l={l} aoFechar={() => setEditando(false)} />;
  return (
    <li className="flex flex-col gap-1 py-2 text-[13px]">
      <Resumo l={l} />
      {l.notas !== undefined && <p className="text-texto-2">{l.notas}</p>}
      {pode && !correndo && (
        <div className="flex items-center gap-1">
          <Button
            variante="fantasma"
            className="h-7 px-2 text-xs"
            onClick={() => setEditando(true)}
          >
            Editar
          </Button>
          <Apagar id={l.id} />
        </div>
      )}
    </li>
  );
}

// a duração editada mantém o início e recalcula o fim (contrato); nota vazia tira a nota. A duração só vai quando
// mudou: o campo mostra minutos e reenviá-lo perderia os segundos do lançamento.
function EmEdicao({ l, aoFechar }: { l: Lancamento; aoFechar: () => void }) {
  const editar = useEditarLancamento();
  const duracaoInicial = formatarDuracao(l.duracaoSeg ?? 0);
  const gravar = ({ duracao, ...d }: DadosDoTempo) =>
    editar.mutate(
      {
        id: l.id,
        mudanca: {
          ...d,
          ...(duracao.trim() === duracaoInicial ? {} : { duracao }),
          notas: d.notas === "" ? null : d.notas,
        },
      },
      { onSuccess: aoFechar },
    );
  return (
    <li className="py-2">
      <FormularioDeTempo
        inicial={{
          duracao: duracaoInicial,
          notas: l.notas ?? "",
          tags: l.tags,
          faturavel: l.faturavel,
        }}
        pendente={editar.isPending}
        erro={editar.error}
        rotulo="Gravar lançamento"
        aoEnviar={gravar}
        aoCancelar={aoFechar}
      />
    </li>
  );
}

function Resumo({ l }: { l: Lancamento }) {
  return (
    <div className="flex flex-wrap items-baseline gap-x-2">
      <span className="font-medium tabular-nums">
        {l.duracaoSeg === undefined ? "Correndo" : formatarDuracao(l.duracaoSeg)}
      </span>
      <span>{l.usuario.nome}</span>
      <span className="text-xs text-muted-foreground tabular-nums">
        {formatarData(l.inicio, true)}
      </span>
      {l.faturavel && <span className="text-xs text-canal-acento-texto">Faturável</span>}
      {l.origem === "importacao" && (
        <span className="text-xs text-muted-foreground">Importado do ClickUp</span>
      )}
      {l.tags.map((t) => (
        <span key={t} className="rounded bg-muted px-1.5 text-xs text-texto-2">
          {t}
        </span>
      ))}
    </div>
  );
}

function Apagar({ id }: { id: string }) {
  const apagar = useApagarLancamento();
  const [confirmando, setConfirmando] = useState(false);
  if (!confirmando) {
    return (
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => setConfirmando(true)}>
        Apagar
      </Button>
    );
  }
  return (
    <span className="flex flex-wrap items-center gap-1 text-xs">
      Apagar o lançamento?
      <Button
        variante="contorno"
        className="h-7 px-2 text-xs text-destructive"
        disabled={apagar.isPending}
        onClick={() => apagar.mutate(id)}
      >
        Apagar lançamento
      </Button>
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        onClick={() => setConfirmando(false)}
      >
        Cancelar
      </Button>
      <ErroPerto texto={mensagemDoErro(apagar.error)} />
    </span>
  );
}
