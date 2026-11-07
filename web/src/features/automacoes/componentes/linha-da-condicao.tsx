import { Button } from "@/ui/button";

import type { Condicao } from "../api/automacoes";
import { condicaoDo, type CondicaoDoCatalogo } from "../api/catalogo";
import { rotuloDoOperador } from "../rotulos";
import { Escolha } from "./campo";
import { idDe, ValorDaCondicao, type PropsDoValor } from "./valor-da-condicao";

interface Props extends PropsDoValor {
  campos: CondicaoDoCatalogo[];
  aoTirar: () => void;
}

const semValor = (op: Condicao["operador"]) => op === "vazio" || op === "vencido";

export function LinhaDaCondicao(p: Props) {
  const { sufixo, catalogo, condicao: c, aoMudar } = p;
  const operadores = condicaoDo(catalogo, c.campo)?.operadores ?? [c.operador];
  const mudarCampo = (campo: Condicao["campo"]) =>
    aoMudar({ campo, operador: condicaoDo(catalogo, campo)?.operadores[0] ?? "e", valor: "" });
  // o valor de um operador não serve para o outro quando muda a forma (sem valor, número de dias)
  const mudarOperador = (operador: Condicao["operador"]) => {
    const mesmaForma =
      semValor(operador) === semValor(c.operador) &&
      (operador === "proximos_dias") === (c.operador === "proximos_dias");
    aoMudar({ ...c, operador, valor: mesmaForma ? c.valor : "" });
  };
  return (
    <div className="grid gap-2 sm:grid-cols-[10rem_9rem_minmax(0,1fr)_auto]">
      <Escolha
        id={`${idDe(sufixo)}-campo`}
        rotulo={`Campo da condição ${sufixo}`}
        valor={c.campo}
        opcoes={p.campos.map((x) => [x.campo, x.rotulo] as const)}
        aoMudar={mudarCampo}
      />
      <Escolha
        id={`${idDe(sufixo)}-operador`}
        rotulo={`Operador da condição ${sufixo}`}
        valor={c.operador}
        opcoes={operadores.map((op) => [op, rotuloDoOperador(c.campo, op)] as const)}
        aoMudar={mudarOperador}
      />
      <ValorDaCondicao {...p} />
      <Button variante="fantasma" aria-label={`Tirar condição ${sufixo}`} onClick={p.aoTirar}>
        Tirar
      </Button>
    </div>
  );
}
