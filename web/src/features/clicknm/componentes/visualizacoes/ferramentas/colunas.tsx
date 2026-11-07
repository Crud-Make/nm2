import type { Campo } from "../../../api/campos";
import type { ColunaVisualizacao } from "../../../api/visualizacoes";
import { moverNaOrdem } from "../../../regras";
import { COLUNAS_FIXAS, ROTULO_DA_COLUNA, rotuloDaColuna } from "../../lista/celula";

const BOTAO = "h-7 rounded-md px-1.5 text-texto-2 hover:bg-pairar hover:text-foreground";
const CLASSE = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";

const chave = (c: ColunaVisualizacao) =>
  c.campo === "campo" ? `campo:${c.campoId ?? ""}` : c.campo;

function colunaDe(valor: string): ColunaVisualizacao | undefined {
  if (valor.startsWith("campo:")) return { campo: "campo", campoId: valor.slice(6) };
  const fixa = COLUNAS_FIXAS.find((c) => c === valor);
  return fixa === undefined ? undefined : { campo: fixa };
}

interface Props {
  colunas: readonly ColunaVisualizacao[];
  campos: readonly Campo[];
  maximo: number;
  // a Lista guarda fixa e largura; o cartão do Quadro, não
  comLargura: boolean;
  aoMudar: (c: ColunaVisualizacao[]) => void;
}

export function EditorDeColunas(p: Props) {
  const nomes = new Map(p.campos.map((c) => [c.id, c]));
  const trocar = (i: number, c: ColunaVisualizacao) =>
    p.aoMudar(p.colunas.map((x, j) => (j === i ? c : x)));
  return (
    <div className="flex flex-col gap-1">
      {p.colunas.length === 0 && <p className="text-muted-foreground">Só o nome da tarefa.</p>}
      <ul className="flex flex-col gap-1">
        {p.colunas.map((c, i) => (
          <li key={chave(c)} className="flex items-center gap-1">
            <span className="min-w-0 flex-1 truncate">{rotuloDaColuna(c, nomes)}</span>
            {p.comLargura && <FixaELargura coluna={c} aoMudar={(nova) => trocar(i, nova)} />}
            <Mover {...p} indice={i} nome={rotuloDaColuna(c, nomes)} />
          </li>
        ))}
      </ul>
      {p.colunas.length < p.maximo && <Acrescentar {...p} />}
    </div>
  );
}

function FixaELargura(p: { coluna: ColunaVisualizacao; aoMudar: (c: ColunaVisualizacao) => void }) {
  const { coluna } = p;
  return (
    <>
      <label className="flex items-center gap-1 text-xs text-texto-2">
        <input
          type="checkbox"
          checked={coluna.fixa ?? false}
          onChange={(e) => p.aoMudar({ ...coluna, fixa: e.target.checked })}
        />
        Fixa
      </label>
      <input
        aria-label="Largura em pixels"
        type="number"
        min={60}
        max={800}
        step={10}
        placeholder="auto"
        className="h-7 w-16 rounded-md border border-input bg-card px-1 text-xs tabular-nums"
        defaultValue={coluna.largura ?? ""}
        onBlur={(e) => {
          const n = Number(e.target.value);
          const largura = e.target.value === "" ? undefined : Math.min(800, Math.max(60, n));
          p.aoMudar({ ...coluna, largura });
        }}
      />
    </>
  );
}

function Mover(p: Props & { indice: number; nome: string }) {
  const { indice, colunas } = p;
  return (
    <>
      <button
        type="button"
        aria-label={`Subir ${p.nome}`}
        className={BOTAO}
        disabled={indice === 0}
        onClick={() => p.aoMudar(moverNaOrdem(colunas, indice, indice - 1))}
      >
        ↑
      </button>
      <button
        type="button"
        aria-label={`Descer ${p.nome}`}
        className={BOTAO}
        disabled={indice === colunas.length - 1}
        onClick={() => p.aoMudar(moverNaOrdem(colunas, indice, indice + 1))}
      >
        ↓
      </button>
      <button
        type="button"
        aria-label={`Tirar ${p.nome}`}
        className={BOTAO}
        onClick={() => p.aoMudar(colunas.filter((_, j) => j !== indice))}
      >
        ×
      </button>
    </>
  );
}

function Acrescentar(p: Props) {
  const usadas = new Set(p.colunas.map(chave));
  const livres = [
    ...COLUNAS_FIXAS.filter((c) => !usadas.has(c)).map((c) => [c, ROTULO_DA_COLUNA[c]] as const),
    ...p.campos
      .filter((c) => !usadas.has(`campo:${c.id}`))
      .map((c) => [`campo:${c.id}`, c.nome] as const),
  ];
  if (livres.length === 0) return null;
  return (
    <select
      aria-label="Acrescentar coluna"
      className={CLASSE}
      value=""
      onChange={(e) => {
        const nova = colunaDe(e.target.value);
        if (nova !== undefined) p.aoMudar([...p.colunas, nova]);
      }}
    >
      <option value="">+ Acrescentar</option>
      {livres.map(([valor, nome]) => (
        <option key={valor} value={valor}>
          {nome}
        </option>
      ))}
    </select>
  );
}
