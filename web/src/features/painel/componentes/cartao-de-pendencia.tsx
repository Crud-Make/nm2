import { cn } from "cn";

import { diaEHora, diaEmSaoPaulo, hora, textoDoVencimento } from "../formatacao";
import { useAbrir } from "./abrir";
import { Icone, type NomeDoIcone } from "./icones";
import type { Cartao, TipoDoCartao } from "./minhas-pendencias-modelo";
import "./painel-pessoal.css";

const DO_TIPO: Record<TipoDoCartao, { icone: NomeDoIcone; rotulo: string }> = {
  tarefa: { icone: "tarefa", rotulo: "Tarefa" },
  audiencia: { icone: "calendario", rotulo: "Audiência" },
  documento: { icone: "documento", rotulo: "Documentos" },
  pendencia: { icone: "alerta", rotulo: "Pendência" },
};

const ETIQUETAS = 4;

function Etiquetas({ itens }: { itens: readonly string[] }) {
  const resto = itens.slice(ETIQUETAS);
  return (
    <ul aria-label="Documentos faltando" className="mt-1.5 flex flex-wrap gap-1">
      {itens.slice(0, ETIQUETAS).map((d) => (
        <li key={d} title={d} className="etiqueta-doc max-w-full truncate rounded px-1.5 text-[11px] leading-[18px]">
          {d}
        </li>
      ))}
      {resto.length > 0 && (
        <li
          title={resto.join(", ")}
          className="rounded bg-muted px-1.5 text-[11px] leading-[18px] font-semibold text-texto-2 tabular-nums"
        >
          +{resto.length}
        </li>
      )}
    </ul>
  );
}

function Selo({ quando, hoje, agora }: { quando: string; hoje: string; agora: Date }) {
  if (Date.parse(quando) < agora.getTime()) {
    return <span className={cn(SELO, "bg-destructive/10 text-destructive")}>Vencido</span>;
  }
  const texto = textoDoVencimento(diaEmSaoPaulo(quando), hoje);
  if (texto !== "vence hoje" && texto !== "vence amanhã") return null;
  return <span className={cn(SELO, "bg-atencao-fundo text-atencao")}>{texto}</span>;
}

const SELO =
  "rounded px-1.5 text-[11px] leading-[18px] font-semibold whitespace-nowrap first-letter:uppercase";

function Rodape({ cartao, hoje, agora }: { cartao: Cartao; hoje: string; agora: Date }) {
  const { tipo, quando } = cartao;
  if (tipo === "audiencia" && quando !== undefined) return <span>Hoje, {hora(quando)}</span>;
  if (tipo === "documento") {
    const n = cartao.faltando.length;
    return <span>{n === 1 ? "1 documento faltando" : `${n} documentos faltando`}</span>;
  }
  if (tipo === "pendencia") return <span>Na controladoria</span>;
  if (quando === undefined) return <span>Sem prazo</span>;
  return (
    <span className="flex min-w-0 items-center gap-2">
      <Selo quando={quando} hoje={hoje} agora={agora} />
      <span className="truncate tabular-nums">Prazo {diaEHora(quando)}</span>
    </span>
  );
}

// uma linha cortada com "…"; o texto inteiro fica no title (spec 098)
function UmaLinha({ texto, classe }: { texto: string; classe: string }) {
  return (
    <span title={texto} className={cn("line-clamp-1", classe)}>
      {texto}
    </span>
  );
}

function Miolo(p: { cartao: Cartao; hoje: string; agora: Date; link?: boolean }) {
  const { cartao, hoje, agora } = p;
  const tipo = DO_TIPO[cartao.tipo];
  return (
    <>
      <span className="flex items-center gap-2 px-3 pt-2.5">
        <span
          className={cn(
            "grid size-6 shrink-0 place-items-center rounded-md",
            cartao.fatal ? "bg-destructive/10 text-destructive" : "icone-azul",
          )}
        >
          <Icone nome={tipo.icone} className="size-3.5" />
        </span>
        <span className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {tipo.rotulo}
        </span>
        {cartao.fatal && (
          <span className="ml-auto text-[11px] font-semibold text-destructive">Prazo fatal</span>
        )}
      </span>
      <span className="block flex-1 px-3 pt-1.5 pb-2.5">
        <UmaLinha texto={cartao.titulo} classe="text-[13px] leading-snug font-semibold" />
        {cartao.cliente !== undefined && (
          <span className="mt-0.5 block truncate text-xs text-muted-foreground">
            Pasta de <span className="cliente-destaque font-semibold">{cartao.cliente}</span>
          </span>
        )}
        {cartao.texto !== undefined && (
          <UmaLinha texto={cartao.texto} classe="mt-1 block text-xs text-texto-2" />
        )}
        {cartao.faltando.length > 0 && <Etiquetas itens={cartao.faltando} />}
      </span>
      <span className="flex min-h-8 items-center gap-2 border-t px-3 py-1 text-xs text-muted-foreground">
        <Rodape cartao={cartao} hoje={hoje} agora={agora} />
        {p.link === true && <Abrir />}
      </span>
    </>
  );
}

const CAIXA = "cartao-pendencia flex h-full min-w-0 flex-col rounded-lg";

function Abrir() {
  return (
    <span className="ml-auto flex shrink-0 items-center gap-1 font-semibold text-primary">
      Abrir
      <Icone nome="seta" className="size-3.5" />
    </span>
  );
}

export function CartaoDePendencia(p: { cartao: Cartao; hoje: string; agora: Date }) {
  const aoClicar = useAbrir(p.cartao.destino);
  return (
    <li className="min-w-0">
      <a
        href={p.cartao.destino}
        onClick={aoClicar}
        data-tipo={p.cartao.tipo}
        data-fatal={p.cartao.fatal}
        className={cn(
          CAIXA,
          "focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
        )}
      >
        <Miolo {...p} link />
      </a>
    </li>
  );
}

// a prévia do exemplo tem a mesma cara, mas não leva a lugar nenhum
export function CartaoDeExemplo(p: { cartao: Cartao; hoje: string; agora: Date }) {
  return (
    <li className="min-w-0">
      <div data-tipo={p.cartao.tipo} data-fatal={p.cartao.fatal} className={CAIXA}>
        <Miolo {...p} />
      </div>
    </li>
  );
}
