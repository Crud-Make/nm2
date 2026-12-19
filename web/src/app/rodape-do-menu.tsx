import { Link } from "@tanstack/react-router";
import { cn } from "cn";

import { itensDeConfiguracao, type ItemPronto } from "./catalogo-do-menu";
import { Icone } from "./icones";
import { MenuSuspenso } from "./menu-suspenso";
import type { Tema } from "./use-tema";

const BOTAO =
  "grid h-8 w-full place-items-center rounded-lg text-[hsl(210_25%_92%/0.7)] hover:bg-[hsl(210_25%_92%/0.1)] hover:text-[hsl(210_25%_92%)] focus-visible:ring-2 focus-visible:ring-[var(--menu-primaria)] focus-visible:outline-none";

function classeDoBloco(recolhido: boolean) {
  return cn("min-w-0 flex-1", recolhido && "md:w-full md:flex-none");
}

interface Props {
  nome: string;
  fotoUrl?: string;
  escritorio: string;
  recolhido: boolean;
  tema: Tema;
  aoMudarTema: (tema: Tema) => void;
  aoSair: () => void;
  saindo: boolean;
  donoPlataforma: boolean;
  configAtiva: boolean;
  aoEscolher: () => void;
}

function iniciais(nome: string) {
  return nome
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((parte) => parte[0] ?? "")
    .join("")
    .toUpperCase();
}

function temaAplicadoEscuro(tema: Tema) {
  if (tema === "escuro") return true;
  if (tema === "claro") return false;
  try {
    return window.matchMedia("(prefers-color-scheme: dark)").matches;
  } catch {
    return false;
  }
}

export function RodapeDoMenu(props: Props) {
  const escuro = temaAplicadoEscuro(props.tema);
  const rotuloTema = escuro
    ? "Mudar para o tema claro"
    : "Mudar para o tema escuro";
  return (
    <div
      className={cn(
        "flex items-center gap-0.5 rounded-xl border border-[hsl(210_25%_92%/0.1)] bg-[hsl(210_25%_92%/0.07)] p-1",
        props.recolhido && "md:flex-col",
      )}
    >
      <Conta {...props} />
      <div className={classeDoBloco(props.recolhido)}>
        <button
          type="button"
          title={rotuloTema}
          aria-label={rotuloTema}
          className={BOTAO}
          onClick={() => props.aoMudarTema(escuro ? "claro" : "escuro")}
        >
          <Icone nome={escuro ? "sol" : "lua"} />
        </button>
      </div>
      <Configuracoes {...props} />
    </div>
  );
}

function Conta({
  nome,
  fotoUrl,
  escritorio,
  recolhido,
  aoSair,
  saindo,
}: Props) {
  return (
    <MenuSuspenso
      rotulo={`Conta de ${nome}`}
      titulo={nome}
      classeDoBloco={classeDoBloco(recolhido)}
      classe={BOTAO}
      icone={
        fotoUrl ? (
          <img
            src={fotoUrl}
            alt=""
            className="h-6 w-6 rounded-full object-cover"
          />
        ) : (
          <span className="grid h-6 w-6 place-items-center rounded-full bg-[#2864FF]/20 text-[10px] font-medium text-[#2864FF]">
            {iniciais(nome)}
          </span>
        )
      }
    >
      {(fechar) => (
        <>
          <p className="truncate px-2 pt-2 text-sm font-medium">{nome}</p>
          <p className="truncate px-2 pb-2 text-[11px] text-muted-foreground">
            {escritorio}
          </p>
          <div role="separator" className="my-1 h-px bg-border" />
          <button
            type="button"
            role="menuitem"
            disabled={saindo}
            className="flex h-9 w-full items-center gap-2 rounded-lg px-2 text-left text-sm text-destructive hover:bg-pairar disabled:opacity-60"
            onClick={() => {
              fechar();
              aoSair();
            }}
          >
            <Icone nome="sair" classe="size-3.5 shrink-0" />
            {saindo ? "Saindo…" : "Sair da conta"}
          </button>
        </>
      )}
    </MenuSuspenso>
  );
}

function Configuracoes({
  donoPlataforma,
  recolhido,
  configAtiva,
  aoEscolher,
}: Props) {
  const itens = itensDeConfiguracao(donoPlataforma);
  // sem item (quem não é dono): sem botão, para não ter menu vazio
  if (itens.length === 0) return null;
  return (
    <MenuSuspenso
      rotulo="Configurações"
      lado="cima-fim"
      ativo={configAtiva}
      classeDoBloco={classeDoBloco(recolhido)}
      classe={BOTAO}
      icone={<Icone nome="engrenagem" />}
    >
      {(fechar) =>
        itens.map((item) => (
          <LinkDaConfig
            key={item.id}
            item={item}
            aoEscolher={aoEscolher}
            aoFechar={fechar}
          />
        ))
      }
    </MenuSuspenso>
  );
}

function LinkDaConfig({
  item,
  aoEscolher,
  aoFechar,
}: {
  item: ItemPronto;
  aoEscolher: () => void;
  aoFechar: () => void;
}) {
  return (
    <Link
      {...item.link}
      role="menuitem"
      activeOptions={{ includeSearch: false }}
      className="flex h-9 items-center gap-2 rounded-lg px-2 text-sm hover:bg-pairar data-[status=active]:font-medium"
      onClick={() => {
        aoFechar();
        aoEscolher();
      }}
    >
      <Icone nome={item.icone} classe="size-3.5 shrink-0" />
      {item.rotulo}
    </Link>
  );
}
