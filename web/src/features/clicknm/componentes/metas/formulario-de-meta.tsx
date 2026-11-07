import { useState, type FormEvent } from "react";

import { useEquipe } from "../../api/arvore";
import { useCriarMeta, useEditarMeta, usePastasDeMetas, type Meta } from "../../api/metas";
import { erroDosCampos } from "../../metas";
import { ErroPerto } from "../erro-perto";
import { EscolhaMultipla } from "../escolha-multipla";
import { BotoesDoFormulario, CAMPO, Campo } from "./partes";

interface Props {
  // sem meta, cria; com meta, edita
  meta?: Meta;
  pastaInicial?: string;
  aoGravar: (meta: Meta) => void;
  aoCancelar: () => void;
}

interface Valores {
  nome: string;
  descricao: string;
  pastaId: string;
  prazo: string;
  cor: string;
  comCor: boolean;
  privada: boolean;
  donoIds: string[];
}

const COR_PADRAO = "#0a5adb";
const CAMPOS_DA_META = ["nome", "descricao", "pastaId", "prazo", "donoIds", "cor"] as const;

function iniciais(p: Props): Valores {
  const m = p.meta;
  return {
    nome: m?.nome ?? "",
    descricao: m?.descricao ?? "",
    pastaId: m === undefined ? (p.pastaInicial ?? "") : (m.pastaId ?? ""),
    prazo: m?.prazo ?? "",
    cor: m?.cor ?? COR_PADRAO,
    comCor: m?.cor !== undefined,
    privada: m?.privada ?? false,
    donoIds: m?.donos.map((d) => d.id) ?? [],
  };
}

function useGravar(p: Props) {
  const criar = useCriarMeta();
  const editar = useEditarMeta(p.meta?.id ?? "");
  const gravacao = p.meta === undefined ? criar : editar;
  const gravar = (v: Valores) => {
    const opcoes = { onSuccess: p.aoGravar };
    if (p.meta !== undefined) return editar.mutate(edicao(v), opcoes);
    const corpo = {
      nome: v.nome.trim(),
      privada: v.privada,
      ...(v.descricao.trim() === "" ? {} : { descricao: v.descricao.trim() }),
      ...(v.pastaId === "" ? {} : { pastaId: v.pastaId }),
      ...(v.prazo === "" ? {} : { prazo: v.prazo }),
      ...(v.comCor ? { cor: v.cor } : {}),
      ...(v.donoIds.length === 0 ? {} : { donoIds: v.donoIds }),
    };
    criar.mutate(corpo, opcoes);
  };
  return { gravar, pendente: gravacao.isPending, erro: gravacao.error };
}

// na edição, o vazio vira null (tira a pasta, o prazo, a cor, a descrição)
function edicao(v: Valores) {
  return {
    nome: v.nome.trim(),
    descricao: v.descricao.trim() === "" ? null : v.descricao.trim(),
    pastaId: v.pastaId === "" ? null : v.pastaId,
    prazo: v.prazo === "" ? null : v.prazo,
    cor: v.comCor ? v.cor : null,
    privada: v.privada,
    donoIds: v.donoIds,
  };
}

export function FormularioDeMeta(p: Props) {
  const [v, setV] = useState(() => iniciais(p));
  const { gravar, pendente, erro } = useGravar(p);
  const erros = erroDosCampos(erro, CAMPOS_DA_META);
  const mudar = (parte: Partial<Valores>) => setV((x) => ({ ...x, ...parte }));
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (v.nome.trim() !== "") gravar(v);
  };
  const doCampo = (campo: string) => (erros.campo === campo ? erros.texto : undefined);
  return (
    <form
      onSubmit={enviar}
      aria-label={p.meta === undefined ? "Meta nova" : "Editar meta"}
      className="flex max-w-lg flex-col gap-3 text-[13px]"
    >
      <h2 className="text-base font-medium">
        {p.meta === undefined ? "Meta nova" : "Editar meta"}
      </h2>
      <NomeEDescricao v={v} mudar={mudar} doCampo={doCampo} />
      <PastaEPrazo v={v} mudar={mudar} doCampo={doCampo} />
      <Donos v={v} mudar={mudar} erro={doCampo("donoIds")} />
      <CorEPrivada v={v} mudar={mudar} erro={doCampo("cor")} />
      <ErroPerto texto={erros.campo === undefined ? erros.texto : undefined} />
      <BotoesDoFormulario
        rotulo={p.meta === undefined ? "Criar meta" : "Gravar meta"}
        desligado={pendente || v.nome.trim() === ""}
        aoCancelar={p.aoCancelar}
      />
    </form>
  );
}

interface PartesProps {
  v: Valores;
  mudar: (parte: Partial<Valores>) => void;
}

function NomeEDescricao(p: PartesProps & { doCampo: (campo: string) => string | undefined }) {
  return (
    <>
      <Campo rotulo="Nome" erro={p.doCampo("nome")}>
        <input
          aria-label="Nome da meta"
          value={p.v.nome}
          maxLength={120}
          onChange={(e) => p.mudar({ nome: e.target.value })}
          aria-invalid={p.doCampo("nome") !== undefined}
          className={CAMPO}
        />
      </Campo>
      <Campo rotulo="Descrição" erro={p.doCampo("descricao")}>
        <textarea
          aria-label="Descrição da meta"
          value={p.v.descricao}
          maxLength={2000}
          rows={2}
          onChange={(e) => p.mudar({ descricao: e.target.value })}
          className="rounded-md border border-input bg-card px-2 py-1.5"
        />
      </Campo>
    </>
  );
}

function PastaEPrazo(p: PartesProps & { doCampo: (campo: string) => string | undefined }) {
  const pastas = usePastasDeMetas();
  return (
    <div className="flex flex-wrap gap-3">
      <Campo rotulo="Pasta" erro={p.doCampo("pastaId")}>
        <select
          aria-label="Pasta da meta"
          value={p.v.pastaId}
          onChange={(e) => p.mudar({ pastaId: e.target.value })}
          className={`${CAMPO} w-56`}
        >
          <option value="">Sem pasta</option>
          {(pastas.data ?? []).map((x) => (
            <option key={x.id} value={x.id}>
              {x.nome}
            </option>
          ))}
        </select>
      </Campo>
      <Campo rotulo="Prazo" erro={p.doCampo("prazo")}>
        <input
          type="date"
          aria-label="Prazo da meta"
          value={p.v.prazo}
          onChange={(e) => p.mudar({ prazo: e.target.value })}
          className={CAMPO}
        />
      </Campo>
    </div>
  );
}

function Donos(p: PartesProps & { erro: string | undefined }) {
  const equipe = useEquipe();
  return (
    <Campo rotulo="Donos (sem escolher, fica quem cria)" erro={p.erro}>
      <EscolhaMultipla
        rotulo="Donos da meta"
        opcoes={equipe.data ?? []}
        escolhidos={p.v.donoIds}
        vazio="Escolher donos"
        aoMudar={(donoIds) => p.mudar({ donoIds })}
      />
    </Campo>
  );
}

function CorEPrivada(p: PartesProps & { erro: string | undefined }) {
  return (
    <div className="flex flex-wrap items-center gap-4">
      <label className="flex items-center gap-1.5 text-texto-2">
        <input
          type="checkbox"
          checked={p.v.comCor}
          onChange={(e) => p.mudar({ comCor: e.target.checked })}
        />
        Cor
      </label>
      {p.v.comCor && (
        <input
          type="color"
          aria-label="Cor da meta"
          value={p.v.cor}
          onChange={(e) => p.mudar({ cor: e.target.value.toLowerCase() })}
          className="h-8 w-10 rounded border"
        />
      )}
      <label className="flex items-center gap-1.5 text-texto-2">
        <input
          type="checkbox"
          checked={p.v.privada}
          onChange={(e) => p.mudar({ privada: e.target.checked })}
        />
        Privada (só os donos veem)
      </label>
      <ErroPerto texto={p.erro} />
    </div>
  );
}
