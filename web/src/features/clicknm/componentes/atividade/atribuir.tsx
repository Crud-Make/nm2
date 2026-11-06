import { useEquipe } from "../../api/arvore";

// "" = ninguém
export function Atribuir(p: { valor: string; aoMudar: (id: string) => void; desligado?: boolean }) {
  const equipe = useEquipe();
  return (
    <label className="flex items-center gap-2 text-xs text-texto-2">
      Atribuir a
      <select
        value={p.valor}
        disabled={p.desligado}
        onChange={(e) => p.aoMudar(e.target.value)}
        className="h-8 rounded-md border bg-background px-2 text-xs"
      >
        <option value="">Ninguém</option>
        {(equipe.data ?? []).map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
    </label>
  );
}
