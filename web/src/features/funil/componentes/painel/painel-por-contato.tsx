import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { textoDoMover, useMoverEtapa, useQuadro, type CartaoFunil } from "../../api/funil";
import { PainelDoContato } from "./painel-do-contato";
import type { Ligacoes, Reunioes, Template } from "./template";

interface Props {
  contatoId: string;
  template: Template;
  ligacoes: Ligacoes;
  reunioes: Reunioes;
  aoFechar: () => void;
}

function Moldura(p: { aoFechar: () => void; children: ReactNode }) {
  return (
    <aside
      role="dialog"
      aria-label="Painel do contato"
      className="fixed inset-y-0 right-0 z-30 flex w-full max-w-md flex-col gap-3 border-l bg-card p-4 shadow-flutuante"
    >
      <div className="flex justify-end">
        <Button variante="fantasma" className="h-8 px-2" onClick={p.aoFechar}>
          Fechar
        </Button>
      </div>
      {p.children}
    </aside>
  );
}

// o painel da 036 aberto de outra tela só pelo contatoId (spec 037-C, decisão 6)
export function PainelPorContato({ contatoId, template, ligacoes, reunioes, aoFechar }: Props) {
  const quadro = useQuadro("");
  if (quadro.isPending) {
    return (
      <Moldura aoFechar={aoFechar}>
        <Carregando rotulo="Carregando o contato">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      </Moldura>
    );
  }
  if (quadro.isLoadingError) {
    return (
      <Moldura aoFechar={aoFechar}>
        <EstadoErro
          mensagem="Não foi possível abrir o painel do contato."
          aoTentar={() => void quadro.refetch()}
        />
      </Moldura>
    );
  }
  const coluna = quadro.data.colunas.find((c) => c.cartoes.some((k) => k.contatoId === contatoId));
  const cartao = coluna?.cartoes.find((k) => k.contatoId === contatoId);
  if (coluna === undefined || cartao === undefined) {
    return (
      <Moldura aoFechar={aoFechar}>
        <EstadoVazio titulo="Este contato não está no funil de vendas." />
      </Moldura>
    );
  }
  return (
    <Encontrado
      cartao={cartao}
      etapaRotulo={coluna.etapa.rotulo}
      template={template}
      ligacoes={ligacoes}
      reunioes={reunioes}
      aoFechar={aoFechar}
    />
  );
}

function Encontrado(p: {
  cartao: CartaoFunil;
  etapaRotulo: string;
  template: Template;
  ligacoes: Ligacoes;
  reunioes: Reunioes;
  aoFechar: () => void;
}) {
  const { cartao, template, ligacoes, reunioes, aoFechar } = p;
  const mover = useMoverEtapa();
  const [erro, setErro] = useState<string | null>(null);
  return (
    <>
      <PainelDoContato
        contato={{ ...cartao, etapaRotulo: p.etapaRotulo }}
        template={template}
        ligacoes={ligacoes}
        reunioes={reunioes}
        aoFechar={aoFechar}
        aoMover={(para) => {
          if (para === cartao.etapaId) return;
          setErro(null);
          mover.mutate(
            { contatoId: cartao.contatoId, de: cartao.etapaId, para, chave: crypto.randomUUID() },
            { onSuccess: aoFechar, onError: (e) => setErro(textoDoMover(e)) },
          );
        }}
      />
      {erro !== null && (
        <p
          role="alert"
          className="fixed right-4 bottom-4 z-40 rounded-md border bg-card px-3 py-2 text-sm"
        >
          {erro}
        </p>
      )}
    </>
  );
}
