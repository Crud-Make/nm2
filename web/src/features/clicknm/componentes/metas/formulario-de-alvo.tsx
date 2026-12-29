import { useState, type FormEvent } from "react";

import { lerNumeroDigitado } from "@/ui/numero";

import { useCriarAlvo, useEditarAlvo } from "../../api/alvos-de-metas";
import type { AlvoDaMeta, TipoDoAlvo } from "../../api/metas";
import { ROTULO_DO_TIPO_DO_ALVO, TIPOS_DO_ALVO, erroDosCampos, paraTexto } from "../../metas";
import { ErroPerto } from "../erro-perto";
import {
  CamposDeTarefas,
  CamposNumericos,
  type PartesDoAlvo,
  type ValoresDoAlvo,
} from "./campos-do-alvo";
import { BotoesDoFormulario, CAMPO, Campo } from "./partes";

interface Props {
  metaId: string;
  // sem alvo, cria; com alvo, edita (o tipo não muda)
  alvo?: AlvoDaMeta;
  aoFechar: () => void;
}

const CAMPOS_DO_ALVO = ["nome", "tipo", "inicio", "alvo", "unidade", "listaId", "tarefaIds"];

function iniciais(a: AlvoDaMeta | undefined): ValoresDoAlvo {
  return {
    nome: a?.nome ?? "",
    inicio: paraTexto(a?.inicio),
    alvo: paraTexto(a?.alvo),
    unidade: a?.unidade ?? "",
    modo: a?.tarefaIds === undefined ? "lista" : "tarefas",
    listaId: a?.listaId ?? "",
    tarefaIds: a?.tarefaIds ?? [],
  };
}

// só os campos do tipo; o servidor recusa (422) campo de outro tipo
function camposDoTipo(tipo: TipoDoAlvo, v: ValoresDoAlvo) {
  if (tipo === "sim_nao") return {};
  if (tipo === "tarefas") {
    return v.modo === "lista" ? { listaId: v.listaId } : { tarefaIds: v.tarefaIds };
  }
  const inicio = lerNumeroDigitado(v.inicio);
  const alvo = lerNumeroDigitado(v.alvo);
  return {
    ...(inicio === undefined ? {} : { inicio }),
    ...(alvo === undefined ? {} : { alvo }),
    ...(v.unidade.trim() === "" ? {} : { unidade: v.unidade.trim() }),
  };
}

function prontoParaGravar(tipo: TipoDoAlvo, v: ValoresDoAlvo) {
  if (v.nome.trim() === "") return false;
  if (tipo === "tarefas") return v.modo === "lista" ? v.listaId !== "" : v.tarefaIds.length > 0;
  if (tipo === "numero" || tipo === "moeda") return lerNumeroDigitado(v.alvo) !== undefined;
  return true;
}

function useGravarAlvo(p: Props) {
  const criar = useCriarAlvo(p.metaId);
  const editar = useEditarAlvo(p.alvo?.id ?? "");
  const gravacao = p.alvo === undefined ? criar : editar;
  const gravar = (tipo: TipoDoAlvo, v: ValoresDoAlvo) => {
    const corpo = { nome: v.nome.trim(), ...camposDoTipo(tipo, v) };
    const opcoes = { onSuccess: p.aoFechar };
    if (p.alvo === undefined) criar.mutate({ ...corpo, tipo }, opcoes);
    else editar.mutate(corpo, opcoes);
  };
  return { gravar, pendente: gravacao.isPending, erro: gravacao.error };
}

export function FormularioDeAlvo(p: Props) {
  const [tipo, setTipo] = useState<TipoDoAlvo>(p.alvo?.tipo ?? "numero");
  const [v, setV] = useState(() => iniciais(p.alvo));
  const { gravar, pendente, erro } = useGravarAlvo(p);
  const erros = erroDosCampos(erro, CAMPOS_DO_ALVO);
  const partes = {
    v,
    mudar: (parte: Partial<ValoresDoAlvo>) => setV((x) => ({ ...x, ...parte })),
    doCampo: (campo: string) => (erros.campo === campo ? erros.texto : undefined),
  };
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (prontoParaGravar(tipo, v)) gravar(tipo, v);
  };
  return (
    <form
      onSubmit={enviar}
      aria-label={p.alvo === undefined ? "Alvo novo" : `Editar ${p.alvo.nome}`}
      className="flex flex-col gap-3 rounded-md border bg-card p-3 text-[13px]"
    >
      <NomeETipo {...partes} tipo={tipo} aoTipo={p.alvo === undefined ? setTipo : undefined} />
      {(tipo === "numero" || tipo === "moeda") && (
        <CamposNumericos {...partes} moeda={tipo === "moeda"} />
      )}
      {tipo === "tarefas" && <CamposDeTarefas {...partes} />}
      <ErroPerto texto={erros.campo === undefined ? erros.texto : undefined} />
      <BotoesDoFormulario
        rotulo={p.alvo === undefined ? "Criar alvo" : "Gravar alvo"}
        desligado={pendente || !prontoParaGravar(tipo, v)}
        aoCancelar={p.aoFechar}
      />
    </form>
  );
}

function NomeETipo(
  p: PartesDoAlvo & {
    tipo: TipoDoAlvo;
    aoTipo: ((tipo: TipoDoAlvo) => void) | undefined;
  },
) {
  return (
    <div className="flex flex-wrap gap-3">
      <Campo rotulo="Nome do alvo" erro={p.doCampo("nome")}>
        <input
          aria-label="Nome do alvo"
          value={p.v.nome}
          maxLength={120}
          onChange={(e) => p.mudar({ nome: e.target.value })}
          className={`${CAMPO} w-72`}
        />
      </Campo>
      <Campo rotulo="Tipo" erro={p.doCampo("tipo")}>
        <select
          aria-label="Tipo do alvo"
          value={p.tipo}
          disabled={p.aoTipo === undefined}
          onChange={(e) => {
            const escolhido = TIPOS_DO_ALVO.find((t) => t === e.target.value);
            if (escolhido !== undefined) p.aoTipo?.(escolhido);
          }}
          className={`${CAMPO} w-40`}
        >
          {TIPOS_DO_ALVO.map((t) => (
            <option key={t} value={t}>
              {ROTULO_DO_TIPO_DO_ALVO[t]}
            </option>
          ))}
        </select>
      </Campo>
    </div>
  );
}
