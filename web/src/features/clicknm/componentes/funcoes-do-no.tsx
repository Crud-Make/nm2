import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAjustarFuncoes, useFuncoes, type Funcao } from "../api/funcoes";
import type { No } from "../api/tipos";
import { textoDaCascata, vaoJunto } from "../funcoes";
import { idDoNo } from "./acoes";
import { ErroPerto, mensagemDoErro } from "./erro-perto";

// a herança é lista → pasta → espaço → padrão do catálogo; o valor herdado é o do nó de cima
function origemDe(no: No, f: Funcao): string {
  if (!f.herdada) return "Própria";
  if (no.tipo === "espaco") return "Padrão";
  if (no.tipo === "lista" && no.lista.pastaId !== undefined) return "Vem da pasta";
  return "Vem do espaço";
}

export function FuncoesDoNo({ no }: { no: No }) {
  const funcoes = useFuncoes(no.tipo, idDoNo(no));
  if (funcoes.isPending) {
    return (
      <Carregando rotulo="Carregando funções">
        <Esqueleto className="h-64 max-w-xl" />
      </Carregando>
    );
  }
  if (funcoes.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as funções."
        aoTentar={() => void funcoes.refetch()}
      />
    );
  }
  if (funcoes.data.length === 0) {
    return <p className="text-[13px] text-muted-foreground">Nenhuma função para ligar aqui.</p>;
  }
  return <ListaDeFuncoes no={no} funcoes={funcoes.data} />;
}

interface Pedido {
  funcao: Funcao;
  ligar: boolean;
  junto: Funcao[];
}

// com cascata prevista, pede a confirmação antes do PUT; o aviso depois vem da resposta
function useAlternar(no: No, funcoes: readonly Funcao[]) {
  const ajustar = useAjustarFuncoes(no.tipo, idDoNo(no));
  const [pedido, setPedido] = useState<Pedido>();
  const [aviso, setAviso] = useState<string>();
  const aplicar = (f: Funcao, ligar: boolean) => {
    setPedido(undefined);
    setAviso(undefined);
    ajustar.mutate(
      { [f.chave]: ligar },
      { onSuccess: (r) => setAviso(textoDaCascata(r.funcoes, r.ligouTambem, r.desligouTambem)) },
    );
  };
  const alternar = (f: Funcao) => {
    const ligar = !f.ligada;
    const junto = vaoJunto(funcoes, f.chave, ligar);
    if (junto.length > 0) return setPedido({ funcao: f, ligar, junto });
    aplicar(f, ligar);
  };
  return { ajustar, pedido, setPedido, aviso, aplicar, alternar };
}

function ListaDeFuncoes({ no, funcoes }: { no: No; funcoes: Funcao[] }) {
  const { ajustar, pedido, setPedido, aviso, aplicar, alternar } = useAlternar(no, funcoes);
  return (
    <div className="flex max-w-xl flex-col gap-3">
      <ul className="divide-y rounded-lg border">
        {funcoes.map((f) => (
          <LinhaDaFuncao
            key={f.chave}
            funcao={f}
            origem={origemDe(no, f)}
            bloqueada={ajustar.isPending || pedido !== undefined}
            aoAlternar={() => alternar(f)}
          />
        ))}
      </ul>
      {pedido !== undefined && (
        <Cascata
          pedido={pedido}
          aoAplicar={() => aplicar(pedido.funcao, pedido.ligar)}
          aoCancelar={() => setPedido(undefined)}
        />
      )}
      {aviso !== undefined && (
        <p role="status" className="text-[13px] text-texto-2">
          {aviso}
        </p>
      )}
      <ErroPerto texto={mensagemDoErro(ajustar.error)} />
    </div>
  );
}

interface LinhaProps {
  funcao: Funcao;
  origem: string;
  bloqueada: boolean;
  aoAlternar: () => void;
}

function LinhaDaFuncao({ funcao, origem, bloqueada, aoAlternar }: LinhaProps) {
  return (
    <li className="flex h-10 items-center gap-3 px-3 text-[13px]">
      <label className="flex min-w-0 flex-1 items-center gap-2">
        <input
          type="checkbox"
          role="switch"
          checked={funcao.ligada}
          disabled={bloqueada}
          onChange={aoAlternar}
        />
        <span className="truncate">{funcao.nome}</span>
      </label>
      <span className="text-xs text-muted-foreground">{origem}</span>
    </li>
  );
}

function Cascata(p: { pedido: Pedido; aoAplicar: () => void; aoCancelar: () => void }) {
  const { funcao, ligar, junto } = p.pedido;
  const nomes = junto.map((f) => f.nome).join(", ");
  const verbo = ligar ? "Ligar" : "Desligar";
  return (
    <div role="alert" className="flex flex-col gap-2 rounded-lg border p-3 text-[13px]">
      <p>
        {verbo} {funcao.nome} {ligar ? "liga" : "desliga"} também: {nomes}.
      </p>
      <div className="flex gap-2">
        <Button className="h-8" onClick={p.aoAplicar}>
          {verbo} {funcao.nome} e {nomes}
        </Button>
        <Button variante="contorno" className="h-8" onClick={p.aoCancelar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
