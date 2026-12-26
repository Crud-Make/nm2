import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useConcluidas, useEquipe, type Colaborador } from "../api/equipe";
import { filtrarPorNome } from "../rotulos";
import { CartaoDoColaborador } from "./cartao-do-colaborador";
import { NovoColaborador } from "./novo-colaborador";

// só admin vê o botão; o servidor recusa com 403 os outros papéis mesmo assim (spec 040, item 6)
export function TelaDaEquipe({ admin }: { admin: boolean }) {
  const [busca, setBusca] = useState("");
  const [convidando, setConvidando] = useState(false);
  const equipe = useEquipe();
  const ids = equipe.data?.map((pessoa) => pessoa.id) ?? [];
  const concluidas = useConcluidas(ids);
  const filtrada = filtrarPorNome(equipe.data ?? [], busca);
  return (
    <main className="min-w-0 space-y-3 px-4 py-3">
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-xl font-semibold">Equipe</h1>
        <Busca valor={busca} aoMudar={setBusca} />
        {admin && (
          <Button
            className="ml-auto h-8 text-[13px]"
            onClick={() => setConvidando(true)}
          >
            Adicionar colaborador
          </Button>
        )}
      </div>
      {convidando && <NovoColaborador aoFechar={() => setConvidando(false)} />}
      <Corpo
        pendente={equipe.isPending}
        erro={equipe.isError}
        aoTentar={() => void equipe.refetch()}
        pessoas={filtrada}
        contagens={concluidas.data}
        contagemPendente={concluidas.isLoading}
        admin={admin}
      />
    </main>
  );
}

function Busca({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (valor: string) => void;
}) {
  return (
    <div className="relative w-full sm:w-64">
      <IconeBusca />
      <Input
        type="search"
        aria-label="Buscar colaborador"
        placeholder="Buscar colaborador..."
        value={valor}
        onChange={(evento) => aoMudar(evento.target.value)}
        className="h-8 pl-8 text-[13px]"
      />
    </div>
  );
}

function IconeBusca() {
  return (
    <svg
      viewBox="0 0 24 24"
      className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.3-4.3" />
    </svg>
  );
}

interface CorpoProps {
  pendente: boolean;
  erro: boolean;
  aoTentar: () => void;
  pessoas: readonly Colaborador[];
  contagens: Record<string, number> | undefined;
  contagemPendente: boolean;
  admin: boolean;
}

function Corpo({
  pendente,
  erro,
  aoTentar,
  pessoas,
  contagens,
  contagemPendente,
  admin,
}: CorpoProps) {
  if (pendente) return <Esqueletos />;
  if (erro) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a equipe. Tente de novo."
        aoTentar={aoTentar}
      />
    );
  }
  if (pessoas.length === 0) {
    return (
      <p className="rounded-lg border bg-card py-16 text-center text-sm text-muted-foreground">
        Nenhum colaborador encontrado
      </p>
    );
  }
  return (
    // lista densa: uma linha por pessoa, áreas marcadas na própria linha
    <ul className="divide-y overflow-hidden rounded-md border bg-card">
      {pessoas.map((pessoa) => (
        <CartaoDoColaborador
          key={pessoa.id}
          pessoa={pessoa}
          concluidas={contagens?.[pessoa.id]}
          carregando={contagemPendente}
          admin={admin}
        />
      ))}
    </ul>
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando a equipe">
      <div className="space-y-1">
        {[0, 1, 2].map((indice) => (
          <Esqueleto key={indice} className="h-10 w-full" />
        ))}
      </div>
    </Carregando>
  );
}
