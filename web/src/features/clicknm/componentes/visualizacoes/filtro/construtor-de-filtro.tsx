import type { Campo } from "../../../api/campos";
import type {
  CondicaoFiltro,
  ConfigVisualizacao,
  DonoVisualizacao,
} from "../../../api/visualizacoes";
import type { DadosDoNo } from "../use-dados-do-no";
import {
  camposDoFiltro,
  operadoresDe,
  operadoresDoCampo,
  ROTULO_DO_CAMPO,
  ROTULO_DO_OPERADOR,
  trocarOperador,
} from "./operadores";
import { ValoresDaCondicao } from "./valores-da-condicao";

type Filtros = NonNullable<ConfigVisualizacao["filtros"]>;

const MAXIMO = 20;
const CLASSE = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";

interface Props {
  dono: DonoVisualizacao;
  filtros: Filtros;
  dados: DadosDoNo;
  aoMudar: (f: Filtros) => void;
}

const chaveDoCampo = (c: CondicaoFiltro) =>
  c.campo === "campo" ? `campo:${c.campoId ?? ""}` : c.campo;

// o campo escolhido traz o primeiro operador que serve para ele, sem valores
function condicaoDoCampo(chave: string, campos: readonly Campo[]): CondicaoFiltro | undefined {
  if (chave.startsWith("campo:")) {
    const campo = campos.find((c) => c.id === chave.slice(6));
    const operador = campo === undefined ? undefined : operadoresDoCampo(campo)[0];
    if (campo === undefined || operador === undefined) return undefined;
    return { campo: "campo", campoId: campo.id, operador, valores: [] };
  }
  const fixo = camposDoFiltro({ tipo: "escritorio" }).find((c) => c === chave);
  const operador = fixo === undefined ? undefined : operadoresDe({ campo: fixo })[0];
  if (fixo === undefined || operador === undefined) return undefined;
  return { campo: fixo, operador, valores: [] };
}

export function ConstrutorDeFiltro({ dono, filtros, dados, aoMudar }: Props) {
  const { condicoes } = filtros;
  const trocar = (i: number, c: CondicaoFiltro | undefined) =>
    aoMudar({
      ...filtros,
      condicoes:
        c === undefined
          ? condicoes.filter((_, j) => j !== i)
          : condicoes.map((x, j) => (j === i ? c : x)),
    });
  const primeira = condicaoDoCampo("status", dados.campos);
  return (
    <div className="flex flex-col gap-2">
      {condicoes.length === 0 && <p className="text-muted-foreground">Nenhum filtro.</p>}
      {condicoes.map((c, i) => (
        <LinhaDaCondicao
          key={i}
          indice={i}
          dono={dono}
          condicao={c}
          filtros={filtros}
          dados={dados}
          aoMudar={(nova) => trocar(i, nova)}
          aoLigar={(ligacao) => aoMudar({ ...filtros, ligacao })}
        />
      ))}
      {condicoes.length < MAXIMO && primeira !== undefined && (
        <button
          type="button"
          className="h-8 self-start rounded-md px-2 text-texto-2 hover:bg-pairar hover:text-foreground"
          onClick={() => aoMudar({ ...filtros, condicoes: [...condicoes, primeira] })}
        >
          + Condição
        </button>
      )}
    </div>
  );
}

interface LinhaProps {
  indice: number;
  dono: DonoVisualizacao;
  condicao: CondicaoFiltro;
  filtros: Filtros;
  dados: DadosDoNo;
  aoMudar: (c: CondicaoFiltro | undefined) => void;
  aoLigar: (l: Filtros["ligacao"]) => void;
}

function LinhaDaCondicao(p: LinhaProps) {
  const { condicao, dados } = p;
  const campo = dados.campos.find((c) => c.id === condicao.campoId);
  return (
    <div className="grid grid-cols-[3rem_1fr_1fr_auto] items-start gap-1">
      <Ligacao {...p} />
      <SeletorDoCampo {...p} />
      <SeletorDoOperador {...p} campo={campo} />
      <button
        type="button"
        aria-label={`Tirar a condição ${p.indice + 1}`}
        className="h-8 rounded-md px-2 text-texto-2 hover:bg-pairar hover:text-foreground"
        onClick={() => p.aoMudar(undefined)}
      >
        ×
      </button>
      <div className="col-span-2 col-start-2">
        <ValoresDaCondicao
          key={`${chaveDoCampo(condicao)}-${condicao.operador}`}
          condicao={condicao}
          campo={campo}
          dados={dados}
          aoMudar={(valores) => p.aoMudar({ ...condicao, valores })}
        />
      </div>
    </div>
  );
}

function SeletorDoCampo({ indice, dono, condicao, dados, aoMudar }: LinhaProps) {
  const filtraveis = dados.campos.filter((c) => operadoresDoCampo(c).length > 0);
  return (
    <select
      aria-label={`Campo da condição ${indice + 1}`}
      className={CLASSE}
      value={chaveDoCampo(condicao)}
      onChange={(e) => aoMudar(condicaoDoCampo(e.target.value, dados.campos))}
    >
      {camposDoFiltro(dono).map((c) => (
        <option key={c} value={c}>
          {ROTULO_DO_CAMPO[c]}
        </option>
      ))}
      {filtraveis.map((c) => (
        <option key={c.id} value={`campo:${c.id}`}>
          {c.nome}
        </option>
      ))}
    </select>
  );
}

function SeletorDoOperador(p: LinhaProps & { campo: Campo | undefined }) {
  const operadores = operadoresDe(p.condicao, p.campo);
  return (
    <select
      aria-label={`Operador da condição ${p.indice + 1}`}
      className={CLASSE}
      value={p.condicao.operador}
      onChange={(e) => {
        const op = operadores.find((o) => o === e.target.value);
        if (op !== undefined) p.aoMudar(trocarOperador(p.condicao, op));
      }}
    >
      {operadores.map((o) => (
        <option key={o} value={o}>
          {ROTULO_DO_OPERADOR[o]}
        </option>
      ))}
    </select>
  );
}

// a primeira linha diz "Onde"; a segunda escolhe E/OU; as outras repetem a escolha
function Ligacao({ indice, filtros, aoLigar }: LinhaProps) {
  if (indice === 0) return <span className="pt-1.5 text-texto-2">Onde</span>;
  if (indice > 1) {
    return <span className="pt-1.5 text-texto-2">{filtros.ligacao === "e" ? "E" : "OU"}</span>;
  }
  return (
    <select
      aria-label="Ligação das condições"
      className={CLASSE}
      value={filtros.ligacao}
      onChange={(e) => aoLigar(e.target.value === "ou" ? "ou" : "e")}
    >
      <option value="e">E</option>
      <option value="ou">OU</option>
    </select>
  );
}
