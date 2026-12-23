import { useRouterState } from "@tanstack/react-router";
import { cn } from "cn";
import { useEffect, useRef, type RefObject } from "react";

import type { IdDoAvatar } from "@/ui/avatar-da-pessoa";

import { BlocoDoMenu } from "./bloco-do-menu";
import { ambienteDaTela, blocosVisiveis, itensDeConfiguracao } from "./catalogo-do-menu";
import { MarcaDoMenu } from "./marca-do-menu";
import "./menu-lateral.css";
import { RodapeDoMenu } from "./rodape-do-menu";
import { SeletorDeAmbiente } from "./seletor-de-ambiente";
import { useAmbiente, type Ambiente } from "./use-ambiente";
import type { Tema } from "./use-tema";

export const ID_DO_MENU = "menu-lateral";

interface Props {
  recolhido: boolean;
  gavetaAberta: boolean;
  aoFecharGaveta: () => void;
  aoFecharComEsc: () => void;
  donoPlataforma: boolean;
  admin: boolean;
  nome: string;
  fotoUrl?: string;
  avatar?: IdDoAvatar;
  escritorio: string;
  tema: Tema;
  aoMudarTema: (tema: Tema) => void;
  aoSair: () => void;
  saindo: boolean;
  // número ao lado do item, pelo id do catálogo (o Chat mostra as não lidas, spec 041 item 27)
  contadores?: Partial<Record<string, number>>;
}

function classeDoMenu(recolhido: boolean, gavetaAberta: boolean) {
  return cn(
    "menu-nm-one fixed inset-y-0 left-0 z-40 flex w-72 flex-col transition-transform duration-200 md:static md:z-auto md:w-64 md:translate-x-0 md:transition-none",
    gavetaAberta ? "translate-x-0" : "-translate-x-full max-md:invisible",
    recolhido && "md:w-[3.75rem]",
  );
}

export function MenuLateral(props: Props) {
  const { ambiente, trocar } = useAmbiente();
  const caminho = useRouterState({ select: (estado) => estado.location.pathname });
  useAmbienteDaRota(caminho, trocar);
  const refDoMenu = useRef<HTMLElement>(null);
  useFecharComEsc(props.gavetaAberta, props.aoFecharComEsc);
  useFocoNoPrimeiroLink(refDoMenu, props.gavetaAberta);
  return (
    <>
      {props.gavetaAberta && <FundoDaGaveta aoFechar={props.aoFecharGaveta} />}
      <nav
        ref={refDoMenu}
        id={ID_DO_MENU}
        aria-label="Menu principal"
        className={classeDoMenu(props.recolhido, props.gavetaAberta)}
      >
        <Miolo {...props} ambiente={ambiente} trocar={trocar} caminho={caminho} />
      </nav>
    </>
  );
}

interface MioloProps extends Props {
  ambiente: Ambiente;
  trocar: (ambiente: Ambiente) => void;
  caminho: string;
}

function Miolo({ ambiente, trocar, caminho, ...props }: MioloProps) {
  const blocos = blocosVisiveis(ambiente, props.donoPlataforma).map((b) => ({
    ...b,
    itens: b.itens.filter((i) => props.admin || i.soAdmin !== true),
  }));
  const configAtiva = itensDeConfiguracao(props.donoPlataforma).some(
    (entrada) => caminho === entrada.caminho || caminho.startsWith(`${entrada.caminho}/`),
  );
  return (
    <>
      <Topo ambiente={ambiente} recolhido={props.recolhido} trocar={trocar} />
      <Lista
        blocos={blocos}
        recolhido={props.recolhido}
        contadores={props.contadores ?? {}}
        aoEscolher={props.aoFecharGaveta}
      />
      <div className={cn("px-3 pt-1.5 pb-2.5", props.recolhido && "md:px-2")}>
        <RodapeDoMenu {...props} configAtiva={configAtiva} aoEscolher={props.aoFecharGaveta} />
      </div>
    </>
  );
}

function Topo({
  ambiente,
  recolhido,
  trocar,
}: {
  ambiente: Ambiente;
  recolhido: boolean;
  trocar: (ambiente: Ambiente) => void;
}) {
  return (
    <div className="flex flex-col items-center px-3 pt-3 pb-0.5">
      <MarcaDoMenu recolhido={recolhido} />
      <div className="mt-2 w-full">
        <SeletorDeAmbiente ambiente={ambiente} recolhido={recolhido} aoTrocar={trocar} />
      </div>
    </div>
  );
}

function Lista({
  blocos,
  recolhido,
  contadores,
  aoEscolher,
}: {
  blocos: ReturnType<typeof blocosVisiveis>;
  recolhido: boolean;
  contadores: Partial<Record<string, number>>;
  aoEscolher: () => void;
}) {
  return (
    <div className="menu-rolagem min-h-0 flex-1 overflow-y-auto px-1.5 pb-2">
      {blocos.map((bloco, indice) => (
        <BlocoDoMenu
          key={bloco.nome}
          bloco={bloco}
          recolhido={recolhido}
          primeiro={indice === 0}
          contadores={contadores}
          aoEscolher={aoEscolher}
        />
      ))}
    </div>
  );
}

// só quando o endereço muda: trocar no seletor não pode ser desfeito pela tela que já está aberta
function useAmbienteDaRota(caminho: string, trocar: (ambiente: Ambiente) => void) {
  useEffect(() => {
    const outro = ambienteDaTela(caminho);
    if (outro) trocar(outro);
  }, [caminho, trocar]);
}

function FundoDaGaveta({ aoFechar }: { aoFechar: () => void }) {
  return (
    <div aria-hidden className="fixed inset-0 z-30 bg-foreground/30 md:hidden" onClick={aoFechar} />
  );
}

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
