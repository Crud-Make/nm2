import { cn } from "cn";

import type { NumerosDoMes } from "../../api/numeros-do-mes";

interface Cartao {
  rotulo: string;
  valor: string;
  frase: string;
  // pede atenção: algo das que faltam ainda não está pronto
  atencao?: boolean;
}

function plural(n: number, um: string, varios: string) {
  return `${n} ${n === 1 ? um : varios}`;
}

function prontidao(n: NumerosDoMes): Cartao[] {
  return [
    {
      rotulo: "Faltam no mês",
      valor: String(n.faltam),
      frase: `de ${n.total} no mês`,
    },
    {
      rotulo: "Sem local nem link",
      valor: String(n.semLocalNemLink),
      frase: n.semLocalNemLink === 0 ? "todas têm onde acontecer" : "precisam de sala ou endereço",
      atencao: n.semLocalNemLink > 0,
    },
    {
      rotulo: "Cliente não ciente",
      valor: String(n.clienteNaoCiente),
      frase: `${plural(n.clienteCiente, "já sabe", "já sabem")} da audiência`,
      atencao: n.clienteNaoCiente > 0,
    },
    {
      rotulo: "Testemunhas pendentes",
      valor: String(n.testemunhasPendentes),
      frase: "ainda sem confirmar presença",
      atencao: n.testemunhasPendentes > 0,
    },
  ];
}

function andamento(n: NumerosDoMes): Cartao[] {
  return [
    {
      rotulo: "Com link",
      valor: String(n.comLink),
      frase: "das que faltam, por vídeo",
    },
    {
      rotulo: "Só local",
      valor: String(n.soLocal),
      frase: "presenciais, sem link",
    },
    {
      rotulo: "Preparo médio",
      valor: `${n.preparoMedio}%`,
      frase: `${plural(n.preparoCompleto, "completa", "completas")} em 100%`,
    },
    {
      rotulo: "Realizadas",
      valor: String(n.realizadas),
      frase: `${plural(n.canceladas, "cancelada ou redesignada", "canceladas ou redesignadas")}`,
    },
  ];
}

// spec 080, item 1: o que exige atenção vem primeiro e com a borda mais forte
export function CartoesDoMes({ numeros }: { numeros: NumerosDoMes }) {
  return (
    <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
      {[...prontidao(numeros), ...andamento(numeros)].map((c) => (
        <li
          key={c.rotulo}
          className={cn(
            "min-w-0 rounded-lg border bg-(--agenda-coluna) px-3 py-2",
            c.atencao === true
              ? "border-l-4 border-(--agenda-linha) border-l-(--agenda-azul)"
              : "border-(--agenda-linha)",
          )}
        >
          <p className="flex items-baseline gap-2">
            <span className="text-2xl leading-7 font-semibold text-(--agenda-titulo) tabular-nums">
              {c.valor}
            </span>
            <span className="truncate text-xs font-medium text-(--agenda-suave)">{c.rotulo}</span>
          </p>
          <p className="truncate text-xs text-(--agenda-suave)" title={c.frase}>
            {c.frase}
          </p>
        </li>
      ))}
    </ul>
  );
}
