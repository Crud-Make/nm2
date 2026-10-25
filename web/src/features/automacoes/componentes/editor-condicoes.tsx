import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { Condicao, Gatilho } from "../api/automacoes";
import { useEtiquetas } from "../api/opcoes";
import { MAXIMO, novaCondicao } from "../regra";
import { CAMPOS, OPERADORES, opcoesDe } from "../rotulos";
import { Escolha, ErroDoCampo } from "./campo";

interface Props {
  gatilho: Gatilho;
  condicoes: Condicao[];
  erros: Record<number, string>;
  erroGeral?: string;
  aoMudar: (c: Condicao[]) => void;
}

const CANAIS = [
  ["whatsapp", "WhatsApp"],
  ["instagram", "Instagram"],
] as const;

// em etiquetas só existe "tem a etiqueta", igualdade exata (spec 018, item 6)
const operadoresDe = (campo: Condicao["campo"]) =>
  campo === "etiquetas" ? ([["e", "tem a etiqueta"]] as const) : opcoesDe(OPERADORES);

export function EditorDeCondicoes({ gatilho, condicoes, erros, erroGeral, aoMudar }: Props) {
  const etiquetas = useEtiquetas();
  const trocar = (i: number, c: Condicao) => aoMudar(condicoes.map((x, j) => (j === i ? c : x)));
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Só se (todas valem)</legend>
      {condicoes.length === 0 && (
        <p className="text-sm text-muted-foreground">Sem condição: vale para todo evento.</p>
      )}
      <datalist id="regra-etiquetas">
        {(etiquetas.data ?? []).map((e) => (
          <option key={e} value={e} />
        ))}
      </datalist>
      {condicoes.map((c, i) => (
        <Linha
          key={i}
          indice={i}
          campos={camposDe(gatilho)}
          condicao={c}
          erro={erros[i]}
          aoMudar={(nova) => trocar(i, nova)}
          aoTirar={() => aoMudar(condicoes.filter((_, j) => j !== i))}
        />
      ))}
      <ErroDoCampo id="regra-condicoes-erro">{erroGeral}</ErroDoCampo>
      {condicoes.length < MAXIMO && (
        <Button variante="contorno" onClick={() => aoMudar([...condicoes, novaCondicao()])}>
          Incluir condição
        </Button>
      )}
    </fieldset>
  );
}

// texto da mensagem só existe no gatilho de mensagem recebida (servidor recusa nos outros)
const camposDe = (gatilho: Gatilho) =>
  opcoesDe(CAMPOS).filter(([c]) => c !== "texto_mensagem" || gatilho === "mensagem.recebida");

interface PropsDaLinha {
  campos: ReturnType<typeof camposDe>;
  indice: number;
  condicao: Condicao;
  erro?: string;
  aoMudar: (c: Condicao) => void;
  aoTirar: () => void;
}

function Linha({ indice, campos, condicao: c, erro, aoMudar, aoTirar }: PropsDaLinha) {
  const n = indice + 1;
  const idDoErro = `regra-condicao-${n}-erro`;
  const mudarCampo = (campo: Condicao["campo"]) =>
    aoMudar({ campo, operador: campo === "etiquetas" ? "e" : c.operador, valor: "" });
  return (
    <div className="space-y-1">
      <div className="grid gap-2 sm:grid-cols-[10rem_9rem_minmax(0,1fr)_auto]">
        <Escolha
          id={`regra-condicao-${n}-campo`}
          rotulo={`Campo da condição ${n}`}
          valor={c.campo}
          opcoes={campos}
          aoMudar={mudarCampo}
        />
        <Escolha
          id={`regra-condicao-${n}-operador`}
          rotulo={`Operador da condição ${n}`}
          valor={c.operador}
          opcoes={operadoresDe(c.campo)}
          aoMudar={(operador) => aoMudar({ ...c, operador })}
        />
        <Valor n={n} condicao={c} erro={erro} aoMudar={aoMudar} />
        <Button variante="fantasma" aria-label={`Tirar condição ${n}`} onClick={aoTirar}>
          Tirar
        </Button>
      </div>
      <ErroDoCampo id={idDoErro}>{erro}</ErroDoCampo>
    </div>
  );
}

function Valor({
  n,
  condicao: c,
  erro,
  aoMudar,
}: { n: number } & Omit<PropsDaLinha, "indice" | "aoTirar" | "campos">) {
  const idDoErro = `regra-condicao-${n}-erro`;
  return c.campo === "canal" ? (
    <Escolha
      id={`regra-condicao-${n}-valor`}
      rotulo={`Valor da condição ${n}`}
      valor={c.valor === "whatsapp" || c.valor === "instagram" ? c.valor : ""}
      vazio="Escolha o canal"
      opcoes={CANAIS}
      aoMudar={(valor) => aoMudar({ ...c, valor })}
    />
  ) : (
    <Input
      aria-label={`Valor da condição ${n}`}
      aria-invalid={erro !== undefined}
      aria-describedby={erro === undefined ? undefined : idDoErro}
      list={c.campo === "etiquetas" ? "regra-etiquetas" : undefined}
      maxLength={200}
      value={c.valor}
      onChange={(e) => aoMudar({ ...c, valor: e.target.value })}
    />
  );
}
