import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useApagarMeta, useEditarMeta, useMeta, type Meta } from "../../api/metas";
import { erroDosCampos, formatarDia } from "../../metas";
import { ErroPerto } from "../erro-perto";
import { LinhaDoAlvo } from "./alvo-da-meta";
import { FormularioDeAlvo } from "./formulario-de-alvo";
import { FormularioDeMeta } from "./formulario-de-meta";
import { ApagarComConfirmacao, BOTAO_PEQUENO, BarraDeProgresso, nomesDos } from "./partes";

interface Props {
  id: string;
  aoVoltar: () => void;
}

export function MetaAberta(p: Props) {
  const meta = useMeta(p.id);
  const [editando, setEditando] = useState(false);
  if (meta.isPending) {
    return (
      <Carregando rotulo="Carregando a meta">
        <Esqueleto className="h-8 w-80" />
        <Esqueleto className="mt-3 h-40" />
      </Carregando>
    );
  }
  if (meta.isLoadingError) {
    if (ehStatus(meta.error, 404)) return <EstadoVazio titulo="Meta não encontrada" />;
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a meta."
        aoTentar={() => void meta.refetch()}
      />
    );
  }
  if (editando) {
    const fechar = () => setEditando(false);
    return <FormularioDeMeta meta={meta.data} aoGravar={fechar} aoCancelar={fechar} />;
  }
  return (
    <section aria-label={`Meta ${meta.data.numero}`} className="flex max-w-3xl flex-col gap-4">
      <AvisoDeFalha consulta={meta} />
      <Cabecalho {...p} meta={meta.data} aoEditar={() => setEditando(true)} />
      <Alvos meta={meta.data} />
    </section>
  );
}

function Cabecalho(p: Props & { meta: Meta; aoEditar: () => void }) {
  const { meta } = p;
  return (
    <header className="flex flex-col gap-2 text-[13px]">
      <Button variante="fantasma" className={`${BOTAO_PEQUENO} self-start`} onClick={p.aoVoltar}>
        Voltar às metas
      </Button>
      <h2 className="flex items-baseline gap-2 text-base font-medium">
        <span className="text-texto-2 tabular-nums">#{meta.numero}</span>
        {meta.nome}
        {meta.arquivadaEm !== undefined && (
          <span className="text-xs font-normal text-muted-foreground">Arquivada</span>
        )}
        {meta.privada && <span className="text-xs font-normal text-muted-foreground">Privada</span>}
      </h2>
      <BarraDeProgresso
        progresso={meta.progresso}
        cor={meta.cor}
        rotulo={`Progresso de ${meta.nome}`}
      />
      <p className="flex flex-wrap gap-x-4 text-texto-2">
        <span>Donos: {nomesDos(meta.donos)}</span>
        <span className="tabular-nums">
          {meta.prazo === undefined ? "Sem prazo" : `Prazo ${formatarDia(meta.prazo)}`}
        </span>
      </p>
      {meta.descricao !== undefined && <p className="whitespace-pre-wrap">{meta.descricao}</p>}
      <AcoesDaMeta meta={meta} aoEditar={p.aoEditar} aoApagada={p.aoVoltar} />
    </header>
  );
}

function AcoesDaMeta(p: { meta: Meta; aoEditar: () => void; aoApagada: () => void }) {
  const editar = useEditarMeta(p.meta.id);
  const apagar = useApagarMeta(p.meta.id);
  const arquivada = p.meta.arquivadaEm !== undefined;
  const erro = erroDosCampos(editar.error ?? apagar.error).texto;
  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-wrap gap-1">
        <Button variante="contorno" className={BOTAO_PEQUENO} onClick={p.aoEditar}>
          Editar meta
        </Button>
        <Button
          variante="fantasma"
          className={BOTAO_PEQUENO}
          disabled={editar.isPending}
          onClick={() => editar.mutate({ arquivada: !arquivada })}
        >
          {arquivada ? "Desarquivar meta" : "Arquivar meta"}
        </Button>
        <ApagarComConfirmacao
          rotulo="Apagar meta"
          confirmar="Apagar meta, alvos e histórico"
          pendente={apagar.isPending}
          aoApagar={() => apagar.mutate(undefined, { onSuccess: p.aoApagada })}
        />
      </div>
      <ErroPerto texto={erro} />
    </div>
  );
}

function Alvos({ meta }: { meta: Meta }) {
  const [criando, setCriando] = useState(false);
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-[13px] font-medium">Alvos</h3>
      {meta.alvos.length === 0 ? (
        <p className="text-[13px] text-muted-foreground">
          Nenhum alvo nesta meta. Sem alvo, o progresso fica em 0%.
        </p>
      ) : (
        <ul aria-label="Alvos" className="flex flex-col divide-y border-y">
          {meta.alvos.map((alvo) => (
            <LinhaDoAlvo key={alvo.id} alvo={alvo} />
          ))}
        </ul>
      )}
      {criando ? (
        <FormularioDeAlvo metaId={meta.id} aoFechar={() => setCriando(false)} />
      ) : (
        <Button
          variante="contorno"
          className={`${BOTAO_PEQUENO} self-start`}
          onClick={() => setCriando(true)}
        >
          Adicionar alvo
        </Button>
      )}
    </div>
  );
}
