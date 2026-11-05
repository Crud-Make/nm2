import { useEquipe } from "../api/arvore";

interface Props {
  privado: boolean;
  membros: string[];
  aoMudar: (parte: { privado?: boolean; membros?: string[] }) => void;
}

// privado = só os membros, o admin e o gestor veem; quem cria entra sempre
export function MembrosDoEspaco({ privado, membros, aoMudar }: Props) {
  return (
    <fieldset className="flex flex-col gap-2 text-sm">
      <label className="flex items-center gap-2">
        <input
          type="checkbox"
          checked={privado}
          onChange={(e) => aoMudar({ privado: e.target.checked })}
        />
        Privado (só os membros, o gestor e o admin veem)
      </label>
      {privado && <Membros membros={membros} aoMudar={(novos) => aoMudar({ membros: novos })} />}
    </fieldset>
  );
}

function Membros({ membros, aoMudar }: { membros: string[]; aoMudar: (m: string[]) => void }) {
  const equipe = useEquipe();
  const alternar = (id: string) =>
    aoMudar(membros.includes(id) ? membros.filter((m) => m !== id) : [...membros, id]);
  if (equipe.isPending) return <p className="text-muted-foreground">Carregando a equipe…</p>;
  if (equipe.isError) {
    return (
      <p role="alert" className="text-destructive">
        Não foi possível carregar a equipe.{" "}
        <button type="button" className="underline" onClick={() => void equipe.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  return (
    <ul
      aria-label="Membros"
      className="flex max-h-48 flex-col gap-1 overflow-y-auto rounded-md border p-2"
    >
      {equipe.data.map((pessoa) => (
        <li key={pessoa.id}>
          <label className="flex items-center gap-2">
            <input
              type="checkbox"
              checked={membros.includes(pessoa.id)}
              onChange={() => alternar(pessoa.id)}
            />
            {pessoa.nome}
          </label>
        </li>
      ))}
    </ul>
  );
}
