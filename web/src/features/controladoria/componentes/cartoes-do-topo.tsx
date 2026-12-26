import { cn } from "cn";

import { Esqueleto } from "@/ui/estado";

import { useResumo, type Foco, type Resumo } from "../api/clientes";
import { Icone, type NomeDoIcone } from "./icones";

interface Cartao {
  foco: Foco;
  rotulo: string;
  icone: NomeDoIcone;
  valor: (r: Resumo) => number;
  detalhe: (r: Resumo) => string;
  // gradiente diagonal na paleta, tom mais claro no topo (telas.md, Paleta)
  tom: string;
}

const plural = (n: number, um: string, varios: string) =>
  `${n} ${n === 1 ? um : varios}`;

// Thiago pediu vidro e degradê nesta tela (spec 087, item 2): exceção à regra de telas.md, só aqui
export const CARTOES: Cartao[] = [
  {
    foco: "finalizadas",
    rotulo: "Finalizadas na semana",
    icone: "ok",
    valor: (r) => r.finalizadasSemana,
    detalhe: (r) => `Semana passada: ${r.finalizadasSemanaPassada}`,
    tom: "bg-linear-to-br from-[#0045d5] to-[#001b7f]", // unslop-ignore: pedido do Thiago 17/12 (spec 087)
  },
  {
    foco: "documentos",
    rotulo: "Pendentes de documento",
    icone: "arquivoAlerta",
    valor: (r) => r.pastasComDocumentoPendente,
    detalhe: (r) =>
      `${plural(r.documentosPendentes, "documento faltando", "documentos faltando")}`,
    tom: "bg-linear-to-br from-[#349dff] to-[#0045d5]", // unslop-ignore: pedido do Thiago 17/12 (spec 087)
  },
  {
    foco: "atencao",
    rotulo: "Precisam de atenção",
    icone: "alarme",
    valor: (r) => r.precisamAtencao,
    detalhe: (r) =>
      `${plural(r.atencaoPrazos, "prazo fatal", "prazos fatais")} · ${plural(r.atencaoPendencias, "pendência", "pendências")}`,
    tom: "bg-linear-to-br from-[#001b7f] to-[#00041c]", // unslop-ignore: pedido do Thiago 17/12 (spec 087)
  },
];

// cada cartão é um recorte da lista; clicar de novo no ativo volta a todas (spec 087, item 3)
export function CartoesDoTopo({
  foco,
  aoFocar,
}: {
  foco: Foco | undefined;
  aoFocar: (foco: Foco | undefined) => void;
}) {
  const resumo = useResumo();
  if (resumo.isPending) return <EsqueletoDosCartoes />;
  const dados = resumo.isError ? undefined : resumo.data;
  return (
    <div className="grid grid-cols-1 gap-2 md:grid-cols-3">
      {CARTOES.map((c) => (
        <CartaoDoTopo
          key={c.foco}
          cartao={c}
          dados={dados}
          ativo={foco === c.foco}
          aoClicar={() => aoFocar(foco === c.foco ? undefined : c.foco)}
        />
      ))}
    </div>
  );
}

interface PropsDoCartao {
  cartao: Cartao;
  dados: Resumo | undefined;
  ativo: boolean;
  aoClicar: () => void;
}

// faixa baixa de 48 px (spec 092 e 098): ícone, rótulo e detalhe à esquerda, número à direita, tudo numa faixa só
function CartaoDoTopo({ cartao, dados, ativo, aoClicar }: PropsDoCartao) {
  const valor = dados === undefined ? undefined : cartao.valor(dados);
  const alerta = cartao.foco === "atencao" && (valor ?? 0) > 0;
  return (
    <button
      type="button"
      aria-pressed={ativo}
      onClick={aoClicar}
      className={cn(
        "group relative isolate flex h-12 items-center gap-2.5 overflow-hidden rounded-lg px-3 text-left text-white outline-none",
        "brightness-95 saturate-90 transition-[filter,box-shadow] duration-150 hover:brightness-110 hover:saturate-110",
        "focus-visible:ring-2 focus-visible:ring-[#349dff] focus-visible:ring-offset-2 focus-visible:ring-offset-background",
        cartao.tom,
        ativo
          ? "ring-2 ring-white/70 brightness-110 saturate-110 ring-inset"
          : "ring-1 ring-white/15 ring-inset",
      )}
    >
      <Vidro />
      <span className="grid size-7 shrink-0 place-items-center rounded-md bg-white/15 ring-1 ring-white/20 backdrop-blur-sm ring-inset">
        <Icone nome={cartao.icone} classe="size-4" />
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-[13px] leading-4 font-medium text-white/95">
          {cartao.rotulo}
        </span>
        <span className="flex min-w-0 items-center gap-1.5 text-xs leading-4 text-white/75">
          {alerta && (
            <span
              aria-hidden
              className="size-2 shrink-0 rounded-full bg-amber-400"
            />
          )}
          <span className="truncate">
            {dados === undefined
              ? "Números indisponíveis"
              : cartao.detalhe(dados)}
          </span>
        </span>
      </span>
      <span className="shrink-0 text-2xl leading-none font-semibold tabular-nums">
        {valor ?? "—"}
      </span>
    </button>
  );
}

// camada de vidro: véu branco translúcido e um reflexo suave no canto de cima
function Vidro() {
  return (
    <>
      <span
        aria-hidden
        className="pointer-events-none absolute inset-0 -z-10 bg-white/[0.04] backdrop-blur-[2px]"
      />
      <span
        aria-hidden
        className="pointer-events-none absolute -top-14 -left-8 -z-10 size-32 rounded-full bg-[radial-gradient(closest-side,rgba(255,255,255,0.22),transparent)] transition-opacity group-hover:opacity-100 opacity-80" // unslop-ignore: pedido do Thiago 17/12 (spec 087)
      />
    </>
  );
}

function EsqueletoDosCartoes() {
  return (
    <div
      role="status"
      aria-label="Carregando os números"
      className="grid grid-cols-1 gap-2 md:grid-cols-3"
    >
      {CARTOES.map((c) => (
        <Esqueleto key={c.foco} className="h-12 rounded-lg" />
      ))}
    </div>
  );
}

export function rotuloDoFoco(foco: Foco) {
  return CARTOES.find((c) => c.foco === foco)?.rotulo ?? "";
}
