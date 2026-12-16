import { Input } from "@/ui/input";

import { useEquipe } from "../../api/chat";
import type { Completado, Faltando } from "../../proposta";

const ROTULOS: Record<Faltando, string> = {
  descricao: "Descrição",
  responsavel: "Responsável",
  prazo: "Prazo",
};

function Responsavel(p: { valor: string; aoMudar: (v: string) => void }) {
  const equipe = useEquipe();
  if (equipe.isError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar a equipe.{" "}
        <button
          type="button"
          className="underline"
          onClick={() => void equipe.refetch()}
        >
          Tentar de novo
        </button>
      </p>
    );
  }
  return (
    <select
      aria-label="Responsável"
      value={p.valor}
      disabled={equipe.isPending}
      onChange={(e) => p.aoMudar(e.target.value)}
      className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
    >
      <option value="">
        {equipe.isPending ? "Carregando equipe..." : "Escolha quem faz"}
      </option>
      {equipe.data?.map((u) => (
        <option key={u.id} value={u.id}>
          {u.nome.trim() === "" ? "Sem nome" : u.nome}
        </option>
      ))}
    </select>
  );
}

function Campo(p: {
  campo: Faltando;
  valor: string;
  aoMudar: (v: string) => void;
}) {
  if (p.campo === "responsavel")
    return <Responsavel valor={p.valor} aoMudar={p.aoMudar} />;
  if (p.campo === "prazo") {
    return (
      <Input
        type="datetime-local"
        aria-label="Prazo"
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    );
  }
  return (
    <Input
      aria-label="Descrição"
      maxLength={500}
      value={p.valor}
      onChange={(e) => p.aoMudar(e.target.value)}
    />
  );
}

// um campo por item de `faltando`; o resto do rascunho só aparece para conferir
export function CamposDaProposta(p: {
  faltando: Faltando[];
  completado: Completado;
  aoMudar: (campo: Faltando, valor: string) => void;
}) {
  if (p.faltando.length === 0) return null;
  return (
    <fieldset className="mt-2 space-y-2 border-t pt-2">
      <legend className="sr-only">Complete para criar</legend>
      {p.faltando.map((campo) => (
        <div key={campo} className="space-y-1">
          <p className="text-xs font-medium">{ROTULOS[campo]}</p>
          <Campo
            campo={campo}
            valor={p.completado[campo] ?? ""}
            aoMudar={(v) => p.aoMudar(campo, v)}
          />
        </div>
      ))}
    </fieldset>
  );
}
