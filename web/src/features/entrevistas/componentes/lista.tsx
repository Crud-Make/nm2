import type { UseQueryResult } from "@tanstack/react-query";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import type { PaginaDeCandidatos } from "../api/candidatos";
import { Cartao } from "./cartao";

const POR_PAGINA = 50;

export function Lista(p: {
  consulta: UseQueryResult<PaginaDeCandidatos>;
  buscando: boolean;
  pagina: number;
  aoPagina: (pagina: number) => void;
  aoAbrir: (id: string) => void;
}) {
  if (p.consulta.isPending) return <Esqueletos />;
  if (p.consulta.isError || p.consulta.data === undefined) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os candidatos. Confira a conexão e tente de novo."
        aoTentar={() => void p.consulta.refetch()}
      />
    );
  }
  if (p.consulta.data.itens.length === 0) return <Vazio buscando={p.buscando} />;
  return (
    <div className="space-y-3">
      <ul className="space-y-2">
        {p.consulta.data.itens.map((candidato) => (
          <li key={candidato.id}>
            <Cartao candidato={candidato} aoAbrir={() => p.aoAbrir(candidato.id)} />
          </li>
        ))}
      </ul>
      <Paginacao
        pagina={p.pagina}
        temMais={p.consulta.data.itens.length === POR_PAGINA}
        aoMudar={p.aoPagina}
      />
    </div>
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando candidatos">
      <div className="space-y-2">
        {[0, 1, 2].map((i) => (
          <Esqueleto key={i} className="h-16 w-full" />
        ))}
      </div>
    </Carregando>
  );
}

function Vazio({ buscando }: { buscando: boolean }) {
  if (buscando) return <EstadoVazio titulo="Nenhum candidato encontrado" />;
  return (
    <EstadoVazio titulo="Nenhum candidato">
      Use Cadastrar candidato para criar o primeiro e gerar o link da foto.
    </EstadoVazio>
  );
}

function Paginacao(p: { pagina: number; temMais: boolean; aoMudar: (pagina: number) => void }) {
  if (p.pagina <= 1 && !p.temMais) return null;
  return (
    <div className="flex items-center justify-between gap-2 text-sm">
      <p className="tabular-nums">Página {p.pagina}</p>
      <div className="flex gap-2">
        <Button
          variante="contorno"
          className="h-8"
          disabled={p.pagina <= 1}
          onClick={() => p.aoMudar(p.pagina - 1)}
        >
          Anterior
        </Button>
        <Button
          variante="contorno"
          className="h-8"
          disabled={!p.temMais}
          onClick={() => p.aoMudar(p.pagina + 1)}
        >
          Próxima
        </Button>
      </div>
    </div>
  );
}
