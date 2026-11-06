import { cn } from "cn";

import type { Modo, PedidoDeMinuta } from "../api/minutas";

export type Esforco = NonNullable<PedidoDeMinuta["esforco"]>;
export type Tamanho = NonNullable<PedidoDeMinuta["tamanho"]>;
export type Planejamento = NonNullable<PedidoDeMinuta["planejamento"]>;

export interface OpcoesDaGeracao {
  esforco: Esforco;
  tamanho: Tamanho;
  planejamento: Planejamento;
}

export const OPCOES_PADRAO: OpcoesDaGeracao = {
  esforco: "equilibrado",
  tamanho: "longo",
  planejamento: "instantanea",
};

// trocar o modo volta às opções padrão dele: o Chat fica em Rápido e Curto (spec 056, itens 7 e 8);
// Chat e Análise são sempre Instantânea
export function opcoesDoModo(modo: Modo): OpcoesDaGeracao {
  if (modo === "chat") return { esforco: "rapido", tamanho: "curto", planejamento: "instantanea" };
  return OPCOES_PADRAO;
}

interface Opcao<T extends string> {
  valor: T;
  rotulo: string;
  frase: string;
}

const ESFORCOS: Opcao<Esforco>[] = [
  { valor: "rapido", rotulo: "Rápido", frase: "Minutas simples, objetivas e mais estáveis" },
  { valor: "equilibrado", rotulo: "Equilibrado", frase: "Análise detalhada para peças padrão" },
  { valor: "profundo", rotulo: "Profundo", frase: "Análise exaustiva para casos complexos" },
];

const TAMANHOS: Opcao<Tamanho>[] = [
  { valor: "curto", rotulo: "Curto", frase: "Direto, sem cortar tese" },
  { valor: "longo", rotulo: "Longo", frase: "Mais desenvolvido" },
];

const PLANEJAMENTOS: Opcao<Planejamento>[] = [
  { valor: "instantanea", rotulo: "Instantânea", frase: "Escreve a minuta direto" },
  {
    valor: "planejada",
    rotulo: "Planejada",
    frase: "A IA mostra o roteiro e espera você aprovar",
  },
];

// esforço, tamanho e Instantânea/Planejada do pedido (spec 056, itens 7 a 9);
// a Planejada só vale na minuta e não no Molde (item 13)
export function EscolhaDaGeracao({
  modo,
  planejavel,
  valor,
  aoMudar,
}: {
  modo: Modo;
  planejavel: boolean;
  valor: OpcoesDaGeracao;
  aoMudar: (opcoes: OpcoesDaGeracao) => void;
}) {
  return (
    <div className="space-y-3">
      <EscolhaDoEsforco
        modo={modo}
        atual={valor.esforco}
        aoMudar={(esforco) => aoMudar({ ...valor, esforco })}
      />
      <Grupo
        nome="tamanho"
        legenda="Tamanho"
        opcoes={TAMANHOS}
        atual={valor.tamanho}
        aoMudar={(tamanho) => aoMudar({ ...valor, tamanho })}
      />
      {planejavel && (
        <Grupo
          nome="planejamento"
          legenda="Como gerar"
          opcoes={PLANEJAMENTOS}
          atual={valor.planejamento}
          aoMudar={(planejamento) => aoMudar({ ...valor, planejamento })}
        />
      )}
    </div>
  );
}

// no Chat o esforço fica em Rápido (item 7): mostra, sem escolha
function EscolhaDoEsforco(p: { modo: Modo; atual: Esforco; aoMudar: (esforco: Esforco) => void }) {
  if (p.modo === "chat") {
    return (
      <p className="text-sm">
        <span className="font-medium">Esforço:</span> Rápido
      </p>
    );
  }
  return (
    <Grupo nome="esforco" legenda="Esforço" opcoes={ESFORCOS} atual={p.atual} aoMudar={p.aoMudar} />
  );
}

export function Grupo<T extends string>(p: {
  nome: string;
  legenda: string;
  opcoes: Opcao<T>[];
  atual: T;
  aoMudar: (valor: T) => void;
}) {
  return (
    <fieldset className="space-y-1">
      <legend className="mb-1 text-sm font-medium">{p.legenda}</legend>
      <div className="flex flex-wrap gap-2">
        {p.opcoes.map((o) => (
          <label
            key={o.valor}
            className={cn(
              "flex min-w-40 flex-1 cursor-pointer items-start gap-2 rounded-lg border px-3 py-2 text-sm",
              o.valor === p.atual ? "border-foreground" : "border-border",
            )}
          >
            <input
              type="radio"
              name={p.nome}
              value={o.valor}
              className="mt-1"
              checked={o.valor === p.atual}
              onChange={() => p.aoMudar(o.valor)}
            />
            <span>
              <span className="block font-medium">{o.rotulo}</span>
              <span className="block text-muted-foreground">{o.frase}</span>
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
