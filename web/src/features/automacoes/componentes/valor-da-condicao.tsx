import { Input } from "@/ui/input";

import type { Condicao } from "../api/automacoes";
import { condicaoDo, type Catalogo } from "../api/catalogo";
import type { Escopo } from "../regra";
import { GRUPOS, opcoesDe, PRIORIDADES, TIPOS } from "../rotulos";
import { Escolha } from "./campo";
import { SeletorDePessoa, SeletorDeStatus, SeletorDeTag } from "./seletores";

const CANAIS = [
  ["whatsapp", "WhatsApp"],
  ["instagram", "Instagram"],
] as const;

export interface PropsDoValor {
  sufixo: string;
  idDoErro: string;
  catalogo: Catalogo;
  escopo: Escopo;
  condicao: Condicao;
  erro?: string;
  aoMudar: (c: Condicao) => void;
}

// "1, ou 2" no rótulo vira "1-ou-2" no id
export const idDe = (sufixo: string) => `regra-condicao-${sufixo.replace(", ou ", "-ou-")}`;

// o seletor do valor vem do tipo que o catálogo dá ao campo; vazio e vencido não comparam com valor
export function ValorDaCondicao(p: PropsDoValor) {
  const { condicao: c } = p;
  if (c.operador === "vazio" || c.operador === "vencido") return <span />;
  if (c.operador === "proximos_dias") return <Texto {...p} numero />;
  const tipo = condicaoDo(p.catalogo, c.campo)?.valor ?? "texto";
  const base = {
    id: `${idDe(p.sufixo)}-valor`,
    rotulo: `Valor da condição ${p.sufixo}`,
    valor: c.valor,
    aoMudar: (valor: string) => p.aoMudar({ ...c, valor }),
  };
  if (c.campo === "canal") return <Fechada {...base} vazio="Escolha o canal" opcoes={CANAIS} />;
  if (tipo === "status") return <SeletorDeStatus {...base} escopo={p.escopo} />;
  if (tipo === "pessoa") return <SeletorDePessoa {...base} />;
  if (tipo === "tag") return <SeletorDeTag {...base} escopo={p.escopo} />;
  if (tipo === "prioridade") return <Fechada {...base} opcoes={opcoesDe(PRIORIDADES)} />;
  if (tipo === "grupo") return <Fechada {...base} opcoes={opcoesDe(GRUPOS)} />;
  if (tipo === "tipo") return <Fechada {...base} opcoes={opcoesDe(TIPOS)} />;
  if (tipo === "fonte") {
    const fontes = p.catalogo.fontes.map((f) => [f.chave, f.rotulo] as const);
    return <Fechada {...base} opcoes={fontes} />;
  }
  if (tipo === "nenhum") return <span />;
  return <Texto {...p} numero={tipo === "numero"} />;
}

interface PropsDaFechada {
  id: string;
  rotulo: string;
  valor: string;
  vazio?: string;
  opcoes: readonly (readonly [string, string])[];
  aoMudar: (v: string) => void;
}

function Fechada(p: PropsDaFechada) {
  return <Escolha {...p} vazio={p.vazio ?? "Escolha o valor"} />;
}

function Texto({
  sufixo,
  idDoErro,
  condicao: c,
  erro,
  aoMudar,
  numero,
}: PropsDoValor & { numero: boolean }) {
  return (
    <Input
      aria-label={numero ? `Dias da condição ${sufixo}` : `Valor da condição ${sufixo}`}
      aria-invalid={erro !== undefined}
      aria-describedby={erro === undefined ? undefined : idDoErro}
      type={numero ? "number" : "text"}
      min={numero ? 1 : undefined}
      max={numero ? 365 : undefined}
      list={c.campo === "etiquetas" ? "regra-etiquetas" : undefined}
      maxLength={200}
      value={c.valor}
      onChange={(e) => aoMudar({ ...c, valor: e.target.value })}
    />
  );
}
