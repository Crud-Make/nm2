import { cn } from "cn";

import type { Modo, PedidoDeMinuta } from "../api/minutas";

export type Esforco = NonNullable<PedidoDeMinuta["esforco"]>;
export type Tamanho = NonNullable<PedidoDeMinuta["tamanho"]>;
export type Planejamento = NonNullable<PedidoDeMinuta["planejamento"]>;

export interface OpcoesDaGeracao {
  esforco: Esforco;
  tamanho: Tamanho;
  planejamento: Planejamento;
  pesquisaWeb: boolean;
}

export const OPCOES_PADRAO: OpcoesDaGeracao = {
  esforco: "equilibrado",
  tamanho: "longo",
  planejamento: "instantanea",
  pesquisaWeb: false,
};

// trocar o modo volta às opções padrão dele: o Chat fica em Rápido e Curto (spec 056, itens 7 e 8);
// Chat e Análise são sempre Instantânea
export function opcoesDoModo(modo: Modo): OpcoesDaGeracao {
  if (modo === "chat")
    return { ...OPCOES_PADRAO, esforco: "rapido", tamanho: "curto" };
  return OPCOES_PADRAO;
}

interface Opcao<T extends string> {
  valor: T;
  rotulo: string;
  frase: string;
}

const ESFORCOS: Opcao<Esforco>[] = [
  {
    valor: "rapido",
    rotulo: "Rápido",
    frase: "Minutas simples, objetivas e mais estáveis",
  },
  {
    valor: "equilibrado",
    rotulo: "Equilibrado",
    frase: "Análise detalhada para peças padrão",
  },
  {
    valor: "profundo",
    rotulo: "Profundo",
    frase: "Análise exaustiva para casos complexos",
  },
];

const TAMANHOS: Opcao<Tamanho>[] = [
  { valor: "curto", rotulo: "Curto", frase: "Direto, sem cortar tese" },
  { valor: "longo", rotulo: "Longo", frase: "Mais desenvolvido" },
];

const PLANEJAMENTOS: Opcao<Planejamento>[] = [
  {
    valor: "instantanea",
    rotulo: "Instantânea",
    frase: "Escreve a minuta direto",
  },
  {
    valor: "planejada",
    rotulo: "Planejada",
    frase: "A IA mostra o roteiro e espera você aprovar",
  },
];

interface PropsDaGeracao {
  modo: Modo;
  planejavel: boolean;
  pesquisavel: boolean;
  valor: OpcoesDaGeracao;
  aoMudar: (opcoes: OpcoesDaGeracao) => void;
}

// esforço, tamanho, Instantânea/Planejada e pesquisa web do pedido (spec 056, itens 7 a 9 e 19);
// a Planejada só vale na minuta e não no Molde (item 13); a pesquisa, na minuta e na análise fora do Molde
export function EscolhaDaGeracao({
  modo,
  planejavel,
  pesquisavel,
  valor,
  aoMudar,
}: PropsDaGeracao) {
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
      {pesquisavel && (
        <ChaveDaPesquisa
          ligada={valor.pesquisaWeb}
          aoMudar={(pesquisaWeb) => aoMudar({ ...valor, pesquisaWeb })}
        />
      )}
    </div>
  );
}

function ChaveDaPesquisa(p: {
  ligada: boolean;
  aoMudar: (ligada: boolean) => void;
}) {
  return (
    <label className="flex items-start gap-2 text-sm">
      <input
        type="checkbox"
        role="switch"
        className="mt-1"
        checked={p.ligada}
        onChange={(e) => p.aoMudar(e.target.checked)}
      />
      <span>
        <span className="block font-medium">Pesquisar na web</span>
        <span className="block text-muted-foreground">
          Pode consultar a internet e mostra as fontes.
        </span>
      </span>
    </label>
  );
}

// no Chat o esforço fica em Rápido (item 7): mostra, sem escolha
function EscolhaDoEsforco(p: {
  modo: Modo;
  atual: Esforco;
  aoMudar: (esforco: Esforco) => void;
}) {
  if (p.modo === "chat") {
    return (
      <p className="text-sm">
        <span className="font-medium">Esforço:</span> Rápido
      </p>
    );
  }
  return (
    <Grupo
      nome="esforco"
      legenda="Esforço"
      opcoes={ESFORCOS}
      atual={p.atual}
      aoMudar={p.aoMudar}
    />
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
