import { cn } from "cn";
import { useEffect, useRef, type RefObject } from "react";

import { gruposVisiveis } from "./catalogo-do-menu";
import { CLASSE_DO_ITEM, GrupoDoMenu } from "./grupo-do-menu";
import { IconePainel, IconeSair } from "./icones";
import { useGruposFechados } from "./use-grupos-fechados";

export const ID_DO_MENU = "menu-lateral";

interface Props {
  recolhido: boolean;
  gavetaAberta: boolean;
  aoFecharGaveta: () => void;
  aoFecharComEsc: () => void;
  aoAlternar: () => void;
  donoPlataforma: boolean;
  aoSair: () => void;
  saindo: boolean;
}

// celular: gaveta por cima da tela; desktop (md): cartão de 232px ou trilho de 64px só com ícones
export function MenuLateral({
  recolhido,
  gavetaAberta,
  aoFecharGaveta,
  aoFecharComEsc,
  aoAlternar,
  donoPlataforma,
  aoSair,
  saindo,
}: Props) {
  const refDoMenu = useRef<HTMLElement>(null);
  useFecharComEsc(gavetaAberta, aoFecharComEsc);
  useFocoNoPrimeiroLink(refDoMenu, gavetaAberta);
  return (
    <>
      {gavetaAberta && <FundoDaGaveta aoFechar={aoFecharGaveta} />}
      <nav
        ref={refDoMenu}
        id={ID_DO_MENU}
        aria-label="Menu principal"
        className={cn(
          "fixed inset-y-0 left-0 z-40 flex w-58 flex-col gap-0.5 rounded-r-2xl bg-card p-3 shadow-flutuante transition-transform duration-200 ease-saida md:static md:z-auto md:my-2 md:ml-2 md:translate-x-0 md:rounded-xl md:border md:shadow-none md:transition-none",
          gavetaAberta ? "translate-x-0" : "-translate-x-full max-md:invisible",
          recolhido ? "md:w-16" : "md:w-58",
        )}
      >
        <BotaoRecolher recolhido={recolhido} aoAlternar={aoAlternar} />
        <GruposDoMenu
          recolhido={recolhido}
          donoPlataforma={donoPlataforma}
          aoEscolher={aoFecharGaveta}
        />
        <BotaoSair recolhido={recolhido} saindo={saindo} aoSair={aoSair} />
      </nav>
    </>
  );
}

interface PropsDosGrupos {
  recolhido: boolean;
  donoPlataforma: boolean;
  aoEscolher: () => void;
}

function GruposDoMenu({ recolhido, donoPlataforma, aoEscolher }: PropsDosGrupos) {
  const { fechado, alternar } = useGruposFechados();
  return gruposVisiveis(donoPlataforma).map((grupo, indice) => (
    <GrupoDoMenu
      key={grupo.id}
      grupo={grupo}
      recolhido={recolhido}
      fechado={fechado(grupo.id)}
      aoAlternar={() => alternar(grupo.id)}
      aoEscolher={aoEscolher}
      primeiro={indice === 0}
    />
  ));
}

// só no desktop: no celular quem abre a gaveta é o botão do cabeçalho
function BotaoRecolher({ recolhido, aoAlternar }: { recolhido: boolean; aoAlternar: () => void }) {
  const rotulo = recolhido ? "Abrir menu" : "Recolher menu";
  return (
    <button
      type="button"
      title={rotulo}
      aria-label={rotulo}
      aria-expanded={!recolhido}
      aria-controls={ID_DO_MENU}
      onClick={aoAlternar}
      className={cn(CLASSE_DO_ITEM, "hidden w-10 justify-center px-0 md:flex")}
    >
      <IconePainel aberto={!recolhido} />
    </button>
  );
}

// só no celular, atrás da gaveta: tocar fora fecha
function FundoDaGaveta({ aoFechar }: { aoFechar: () => void }) {
  return (
    <div aria-hidden className="fixed inset-0 z-30 bg-foreground/30 md:hidden" onClick={aoFechar} />
  );
}

// no fim do menu, como no menu do perfil; recolhido, fica só o ícone com o nome no title
function BotaoSair({
  recolhido,
  saindo,
  aoSair,
}: {
  recolhido: boolean;
  saindo: boolean;
  aoSair: () => void;
}) {
  const rotulo = saindo ? "Saindo…" : "Sair";
  return (
    <button
      type="button"
      title={recolhido ? rotulo : undefined}
      onClick={aoSair}
      disabled={saindo}
      className={cn(CLASSE_DO_ITEM, "mt-auto", recolhido && "md:w-10 md:justify-center md:px-0")}
    >
      <IconeSair />
      <span className={cn(recolhido && "md:sr-only")}>{rotulo}</span>
    </button>
  );
}

// ao abrir a gaveta, o foco vai para o primeiro link visível (o de grupo fechado não recebe)
function useFocoNoPrimeiroLink(refDoMenu: RefObject<HTMLElement | null>, gavetaAberta: boolean) {
  useEffect(() => {
    if (!gavetaAberta) return;
    const links = Array.from(refDoMenu.current?.querySelectorAll("a") ?? []);
    links.find((link) => link.offsetParent !== null)?.focus();
  }, [refDoMenu, gavetaAberta]);
}

function useFecharComEsc(ativo: boolean, aoFechar: () => void) {
  useEffect(() => {
    if (!ativo) return;
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key === "Escape") aoFechar();
    };
    document.addEventListener("keydown", aoTeclar);
    return () => document.removeEventListener("keydown", aoTeclar);
  }, [ativo, aoFechar]);
}
