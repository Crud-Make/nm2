import type { Campo } from "../../../api/campos";
import type { CondicaoFiltro } from "../../../api/visualizacoes";
import { doCampo, paraCampo } from "../../../datas";
import { GRUPOS, ROTULO_DO_GRUPO } from "../../../regras";
import {
  PRIORIDADES,
  ROTULO_DA_PRIORIDADE,
  ROTULO_DO_TIPO,
  TIPOS_DO_SISTEMA,
} from "../../../rotulos";
import { centavosDe, comoNumero, comoTexto, lerNumeroBr } from "../../campos/valores";
import { EscolhaMultipla } from "../../escolha-multipla";
import type { DadosDoNo } from "../use-dados-do-no";
import { quantosValores } from "./operadores";

interface Opcao {
  id: string;
  nome: string;
  cor?: string;
}

type Editor =
  | { tipo: "escolha"; opcoes: Opcao[] }
  | { tipo: "data" }
  | { tipo: "numero"; moeda: boolean }
  | { tipo: "texto" }
  | { tipo: "caixa" };

const escolha = (opcoes: Opcao[]): Editor => ({ tipo: "escolha", opcoes });

function editorDoCampo(campo: Campo, dados: DadosDoNo): Editor {
  if (campo.tipo === "lista_suspensa" || campo.tipo === "etiquetas") {
    return escolha((campo.config.opcoes ?? []).map((o) => ({ ...o, id: o.id ?? o.nome })));
  }
  if (campo.tipo === "pessoas") return escolha(dados.equipe);
  if (campo.tipo === "caixa") return { tipo: "caixa" };
  if (campo.tipo === "data") return { tipo: "data" };
  if (["numero", "moeda", "avaliacao", "progresso"].includes(campo.tipo)) {
    return { tipo: "numero", moeda: campo.tipo === "moeda" };
  }
  return { tipo: "texto" };
}

function editorDe(c: CondicaoFiltro, campo: Campo | undefined, dados: DadosDoNo): Editor {
  switch (c.campo) {
    case "campo":
      return campo === undefined ? { tipo: "texto" } : editorDoCampo(campo, dados);
    case "status":
      return escolha(dados.status);
    case "grupo":
      return escolha(GRUPOS.map((g) => ({ id: g, nome: ROTULO_DO_GRUPO[g] })));
    case "responsavel":
      return escolha([{ id: "eu", nome: "Eu" }, ...dados.equipe]);
    case "criadaPor":
      return escolha(dados.equipe);
    case "prioridade":
      return escolha(PRIORIDADES.map((p) => ({ id: p, nome: ROTULO_DA_PRIORIDADE[p] })));
    case "tag":
      return escolha(dados.tags);
    case "tipo":
      return escolha(TIPOS_DO_SISTEMA.map((t) => ({ id: t, nome: ROTULO_DO_TIPO[t] })));
    case "tipoId":
      return escolha(dados.tipos);
    case "lista":
      return escolha(dados.listas);
    default:
      return { tipo: "data" };
  }
}

interface Props {
  condicao: CondicaoFiltro;
  campo: Campo | undefined;
  dados: DadosDoNo;
  aoMudar: (valores: unknown[]) => void;
}

export function ValoresDaCondicao({ condicao, campo, dados, aoMudar }: Props) {
  const quantos = quantosValores(condicao.operador);
  if (quantos === 0) return null;
  const valores = condicao.valores ?? [];
  const editor = editorDe(condicao, campo, dados);
  if (editor.tipo === "escolha") {
    return (
      <EscolhaMultipla
        rotulo="Valores"
        opcoes={editor.opcoes}
        escolhidos={valores.map(comoTexto)}
        vazio="Escolha"
        aoMudar={aoMudar}
      />
    );
  }
  const n = quantos === 2 ? 2 : 1;
  const mudarUm = (i: number, v: unknown) => {
    const novos = Array.from({ length: n }, (_, j) => (j === i ? v : (valores[j] ?? "")));
    aoMudar(novos);
  };
  return (
    <div className="flex items-center gap-1">
      {Array.from({ length: n }, (_, i) => (
        <Valor key={i} editor={editor} valor={valores[i]} aoMudar={(v) => mudarUm(i, v)} />
      ))}
    </div>
  );
}

const CLASSE = "h-8 w-full min-w-0 rounded-md border border-input bg-card px-2 text-[13px]";

function Valor(p: { editor: Editor; valor: unknown; aoMudar: (v: unknown) => void }) {
  const { editor, valor, aoMudar } = p;
  if (editor.tipo === "caixa") {
    return (
      <select
        aria-label="Valor"
        className={CLASSE}
        value={valor === true ? "sim" : valor === false ? "nao" : ""}
        onChange={(e) => aoMudar(e.target.value === "" ? "" : e.target.value === "sim")}
      >
        <option value="">Escolha</option>
        <option value="sim">Marcado</option>
        <option value="nao">Desmarcado</option>
      </select>
    );
  }
  if (editor.tipo === "data") {
    const dia = typeof valor === "string" && valor !== "" ? paraCampo(valor, false) : "";
    return (
      <input
        type="date"
        aria-label="Data"
        className={CLASSE}
        value={dia}
        onChange={(e) => aoMudar(doCampo(e.target.value, false) ?? "")}
      />
    );
  }
  return <ValorDigitado editor={editor} valor={valor} aoMudar={aoMudar} />;
}

function ValorDigitado(p: { editor: Editor; valor: unknown; aoMudar: (v: unknown) => void }) {
  const moeda = p.editor.tipo === "numero" && p.editor.moeda;
  const n = comoNumero(p.valor);
  // no jeito brasileiro, para o lerNumeroBr não tomar o ponto por milhar
  const mostrado =
    n === undefined ? comoTexto(p.valor) : String(moeda ? n / 100 : n).replace(".", ",");
  const ler = (texto: string) => {
    if (p.editor.tipo !== "numero") return texto;
    return (moeda ? centavosDe(texto) : lerNumeroBr(texto)) ?? "";
  };
  return (
    <input
      aria-label="Valor"
      inputMode={p.editor.tipo === "numero" ? "decimal" : undefined}
      maxLength={200}
      className={CLASSE}
      defaultValue={mostrado}
      onBlur={(e) => p.aoMudar(ler(e.target.value))}
      onKeyDown={(e) => e.key === "Enter" && p.aoMudar(ler(e.currentTarget.value))}
    />
  );
}
