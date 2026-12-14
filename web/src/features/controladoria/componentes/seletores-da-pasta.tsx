import { useId } from "react";

import { useAreas, useEquipe } from "../api/clientes";
import { mensagemDeGravacao, useEditarPasta, type Pasta } from "../api/pasta";

const SELETOR =
  "block h-9 w-full rounded-lg border border-input bg-card px-2 text-sm";

function Seletor({
  rotulo,
  valor,
  opcoes,
  vazio,
  aoTrocar,
  pendente,
  erro,
}: {
  rotulo: string;
  valor: string;
  opcoes: { valor: string; rotulo: string }[];
  vazio?: string;
  aoTrocar: (valor: string) => void;
  pendente: boolean;
  erro?: unknown;
}) {
  const id = useId();
  return (
    <div className="space-y-1">
      <label htmlFor={id} className="block text-xs text-muted-foreground">
        {rotulo}
      </label>
      <select
        id={id}
        value={valor}
        disabled={pendente}
        onChange={(e) => aoTrocar(e.target.value)}
        className={SELETOR}
      >
        {vazio !== undefined && <option value="">{vazio}</option>}
        {opcoes.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
      {erro !== undefined && erro !== null && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDeGravacao(erro)}
        </p>
      )}
    </div>
  );
}

// advogado ou estagiário responsável, da equipe do escritório (ClientePastaPage.tsx:325-337)
export function SeletorDeResponsavel({
  pasta,
  campo,
  rotulo,
}: {
  pasta: Pasta;
  campo: "advogadoId" | "estagiarioId";
  rotulo: string;
}) {
  const equipe = useEquipe();
  const editar = useEditarPasta();
  const atual =
    (campo === "advogadoId" ? pasta.advogado : pasta.estagiario)?.id ?? "";
  const opcoes = (equipe.data ?? []).map((u) => ({
    valor: u.id,
    rotulo: u.nome,
  }));
  return (
    <Seletor
      rotulo={rotulo}
      valor={atual}
      opcoes={opcoes}
      vazio="Sem responsável"
      pendente={editar.isPending || equipe.isPending}
      erro={editar.error ?? (equipe.isError ? equipe.error : undefined)}
      aoTrocar={(v) => {
        const id = v === "" ? null : v;
        editar.mutate({
          id: pasta.id,
          campos:
            campo === "advogadoId" ? { advogadoId: id } : { estagiarioId: id },
        });
      }}
    />
  );
}

// área jurídica pela lista do escritório (ClientePastaPage.tsx:317-323)
export function SeletorDeArea({ pasta }: { pasta: Pasta }) {
  const areas = useAreas();
  const editar = useEditarPasta();
  const opcoes = (areas.data ?? []).map((o) => ({
    valor: o.chave,
    rotulo: o.rotulo,
  }));
  if (!opcoes.some((o) => o.valor === pasta.area)) {
    opcoes.unshift({ valor: pasta.area, rotulo: pasta.area });
  }
  return (
    <Seletor
      rotulo="Área jurídica"
      valor={pasta.area}
      opcoes={opcoes}
      pendente={editar.isPending || areas.isPending}
      erro={editar.error ?? (areas.isError ? areas.error : undefined)}
      aoTrocar={(area) => {
        if (area !== pasta.area)
          editar.mutate({ id: pasta.id, campos: { area } });
      }}
    />
  );
}
