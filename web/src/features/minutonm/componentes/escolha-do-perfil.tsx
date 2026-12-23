import { useEffect } from "react";

import { Label } from "@/ui/label";

import { usePerfis } from "../api/perfis";

// seletor Perfil da caixa (minuta e análise; no chat não aparece): "Sem perfil" segue o estilo automático
export function EscolhaDoPerfil({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (id: string) => void;
}) {
  const perfis = usePerfis();
  // perfil apagado (aqui ou em outra aba) some da lista: a escolha volta a "Sem perfil"
  const sumiu =
    perfis.isSuccess &&
    valor !== "" &&
    !perfis.data.some((p) => p.id === valor);
  useEffect(() => {
    if (sumiu) aoMudar("");
  }, [sumiu, aoMudar]);
  return (
    <div className="space-y-1">
      <Label htmlFor="perfil-da-minuta">Perfil</Label>
      <select
        id="perfil-da-minuta"
        className="h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm"
        value={valor}
        disabled={!perfis.isSuccess}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">
          {perfis.isPending
            ? "Lendo os perfis…"
            : perfis.isError
              ? "Não foi possível ler os perfis"
              : "Sem perfil"}
        </option>
        {perfis.data?.map((p) => (
          <option key={p.id} value={p.id}>
            {p.nome}
          </option>
        ))}
      </select>
    </div>
  );
}
