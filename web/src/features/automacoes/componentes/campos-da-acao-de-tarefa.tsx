import type { ReactNode } from "react";

import type { Acao } from "../api/automacoes";
import type { CampoDaAcao } from "../api/catalogo";
import type { Escopo } from "../regra";
import { CRITERIOS, MODOS, opcoesDe, PRIORIDADES } from "../rotulos";
import { CAMPO, Escolha } from "./campo";
import {
  SeletorDeLista,
  SeletorDePastaDeSprints,
  SeletorDePessoas,
  SeletorDeStatus,
  SeletorDeTag,
} from "./seletores";

interface Props {
  n: number;
  acao: Acao;
  campos: CampoDaAcao[];
  escopo: Escopo;
  invalido: boolean;
  aoMudar: (a: Acao) => void;
}

type PropsDoCampo = Omit<Props, "campos"> & { id: string; campo: CampoDaAcao };

// cada tipo de campo do catálogo tem o seu seletor; template, etiquetas e destino são da regra de conversa
// (campos-da-acao.tsx)
const SELETORES: Partial<Record<CampoDaAcao["tipo"], (p: PropsDoCampo) => ReactNode>> = {
  status: ({ id, n, acao: a, escopo, aoMudar }) => (
    <SeletorDeStatus
      {...{ id, escopo }}
      rotulo={`Status da ação ${n}`}
      valor={a.statusId ?? ""}
      aoMudar={(statusId) => aoMudar({ ...a, statusId })}
    />
  ),
  tag: ({ id, n, acao: a, escopo, aoMudar }) => (
    <SeletorDeTag
      {...{ id, escopo }}
      rotulo={`Tag da ação ${n}`}
      valor={a.tagId ?? ""}
      aoMudar={(tagId) => aoMudar({ ...a, tagId })}
    />
  ),
  lista: ({ id, n, acao: a, aoMudar }) => (
    <SeletorDeLista
      id={id}
      rotulo={`Lista da ação ${n}`}
      valor={a.listaId ?? ""}
      aoMudar={(listaId) => aoMudar({ ...a, listaId })}
    />
  ),
  // definir_responsavel usa usuarioIds; triar, candidatos (o nome vem do catálogo)
  pessoas: ({ n, acao: a, campo, invalido, aoMudar }) => {
    const triar = campo.nome === "candidatos";
    const valor = (triar ? a.candidatos : a.usuarioIds) ?? [];
    return (
      <SeletorDePessoas
        rotulo={triar ? `Candidatos da ação ${n}` : `Pessoas da ação ${n}`}
        valor={valor}
        invalido={invalido && (triar || a.modo !== "substituir") && valor.length === 0}
        idDoErro={`regra-acao-${n}-erro`}
        aoMudar={(ids) => aoMudar(triar ? { ...a, candidatos: ids } : { ...a, usuarioIds: ids })}
      />
    );
  },
  prioridade: ({ id, n, acao: a, campo, aoMudar }) => (
    <Escolha
      id={id}
      rotulo={`Prioridade da ação ${n}`}
      valor={a.prioridade ?? ""}
      vazio={campo.obrigatorio ? "Escolha a prioridade" : "Sem prioridade (opcional)"}
      opcoes={opcoesDe(PRIORIDADES)}
      aoMudar={(prioridade) => aoMudar({ ...a, prioridade })}
    />
  ),
  modo: ({ id, n, acao: a, aoMudar }) => (
    <Escolha
      id={id}
      rotulo={`Modo da ação ${n}`}
      valor={a.modo ?? ""}
      vazio="Escolha o modo"
      opcoes={opcoesDe(MODOS)}
      aoMudar={(modo) => aoMudar({ ...a, modo })}
    />
  ),
  criterio: ({ id, n, acao: a, aoMudar }) => (
    <Escolha
      id={id}
      rotulo={`Critério da ação ${n}`}
      valor={a.criterio ?? ""}
      vazio="Escolha o critério"
      opcoes={opcoesDe(CRITERIOS)}
      aoMudar={(criterio) => aoMudar({ ...a, criterio })}
    />
  ),
  numero: ({ id, n, acao: a, invalido, aoMudar }) => (
    <input
      id={id}
      type="number"
      min={1}
      max={60}
      step={1}
      aria-invalid={invalido && a.prazoDiasUteis !== undefined}
      aria-label={`Prazo em dias úteis da ação ${n}`}
      placeholder="Prazo em dias úteis (opcional)"
      className={CAMPO}
      value={a.prazoDiasUteis ?? ""}
      onChange={(e) => {
        const dias = e.target.value === "" ? undefined : Number(e.target.value);
        aoMudar({ ...a, prazoDiasUteis: dias });
      }}
    />
  ),
  texto: ({ n, acao: a, invalido, aoMudar }) => (
    <textarea
      aria-label={`Texto da ação ${n}`}
      aria-invalid={invalido && (a.texto ?? "").trim() === ""}
      className={`${CAMPO} h-20 py-2`}
      maxLength={2000}
      value={a.texto ?? ""}
      onChange={(e) => aoMudar({ ...a, texto: e.target.value })}
    />
  ),
};

const pastaDeSprints = ({ id, n, acao: a, aoMudar }: PropsDoCampo) => (
  <SeletorDePastaDeSprints
    id={id}
    rotulo={`Pasta de sprints da ação ${n}`}
    valor={a.pastaId ?? ""}
    aoMudar={(pastaId) => aoMudar({ ...a, pastaId })}
  />
);

// o contrato não tem tipo de campo para a pasta de sprints: o nome pastaId (mandar_para_sprint_atual, 055-J)
// ganha o seletor dela, seja qual for o tipo que o catálogo mande
function seletorDe(c: CampoDaAcao) {
  if (c.nome === "pastaId") return pastaDeSprints;
  return SELETORES[c.tipo];
}

export function CamposDaAcaoDeTarefa({ campos, ...p }: Props) {
  return (
    <div className="space-y-2">
      {campos.map((c) => (
        <div key={c.nome}>
          {seletorDe(c)?.({ ...p, campo: c, id: `regra-acao-${p.n}-${c.nome}` })}
        </div>
      ))}
    </div>
  );
}
