import { useState } from "react";

import { Button } from "@/ui/button";

import { NOMES_DO_TIPO } from "../formatacao-da-biblioteca";
import { CampoDeInstrucao } from "./campo-de-instrucao";
import type { CamposDoPedido } from "./campos-do-pedido";
import { gatilhoNoFim } from "./gatilho-da-caixa";
import { MenuDaBiblioteca } from "./menu-da-biblioteca";
import { MenuDePrompts } from "./menu-de-prompts";
import { SalvarComoPrompt } from "./salvar-como-prompt";
import { useUsarNaCaixa, type ContextoDaCaixa } from "./usar-na-caixa";

interface Props {
  campos: CamposDoPedido;
  trocaModo: boolean;
  contexto: ContextoDaCaixa;
  aoMudar: (campos: CamposDoPedido) => void;
}

const DICA =
  'Digite "/" para usar um prompt salvo ou "@" para pôr um item da Biblioteca.';

// a instrução do pedido: "/" abre os prompts e "@" a Biblioteca (spec 056, itens 20 e 21)
export function CaixaDaInstrucao({
  campos,
  trocaModo,
  contexto,
  aoMudar,
}: Props) {
  // Esc fecha o menu da palavra em que está; uma palavra nova abre de novo
  const [fechadoEm, setFechadoEm] = useState<number | null>(null);
  const usar = useUsarNaCaixa({ campos, trocaModo, contexto, aoMudar });
  const gatilho = gatilhoNoFim(campos.instrucao);
  const aberto =
    gatilho !== null && gatilho.inicio !== fechadoEm ? gatilho : null;
  return (
    <div className="space-y-2">
      <CampoDeInstrucao
        valor={campos.instrucao}
        dica={DICA}
        aoMudar={(instrucao) => aoMudar({ ...campos, instrucao })}
        aoTeclar={(evento) => {
          if (evento.key !== "Escape" || aberto === null) return;
          evento.preventDefault();
          setFechadoEm(aberto.inicio);
        }}
      />
      {aberto?.tipo === "/" && (
        <MenuDePrompts
          busca={aberto.busca}
          aoEscolher={(p) => usar.prompt(aberto.inicio, p.texto, p.modo)}
        />
      )}
      {aberto?.tipo === "@" && (
        <MenuDaBiblioteca
          busca={aberto.busca}
          aoEscolher={(i) => usar.item(aberto.inicio, i)}
        />
      )}
      {usar.aviso !== null && (
        <p role="alert" className="text-sm text-destructive">
          {usar.aviso}
        </p>
      )}
      <DaBiblioteca contexto={contexto} />
      <SalvarComoPrompt texto={campos.instrucao} modo={campos.modo} />
    </div>
  );
}

// o que o "@" pôs no contexto: documentos e peças, e a legislação do pedido
function DaBiblioteca({ contexto }: { contexto: ContextoDaCaixa }) {
  const { itens, artigos } = contexto;
  if (itens.length === 0 && artigos.length === 0) return null;
  return (
    <ul
      aria-label="Biblioteca e legislação no contexto"
      className="divide-y border-y text-sm"
    >
      {itens.map((item) => (
        <Linha
          key={item.id}
          texto={`${NOMES_DO_TIPO[item.tipo]}: ${item.nome}`}
          aoTirar={() =>
            contexto.aoMudarItens(itens.filter((i) => i.id !== item.id))
          }
        />
      ))}
      {artigos.map((a) => (
        <Linha
          key={`${a.norma}-${a.numero}`}
          texto={`Legislação: ${a.norma} ${a.numero}`}
          aoTirar={() =>
            contexto.aoMudarArtigos(artigos.filter((b) => b !== a))
          }
        />
      ))}
    </ul>
  );
}

function Linha({ texto, aoTirar }: { texto: string; aoTirar: () => void }) {
  return (
    <li className="flex items-center justify-between gap-2 py-1">
      <span className="truncate">{texto}</span>
      <Button
        variante="fantasma"
        className="h-8"
        aria-label={`Tirar ${texto}`}
        onClick={aoTirar}
      >
        Tirar
      </Button>
    </li>
  );
}
