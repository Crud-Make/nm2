import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { type Caixa, useEditarCaixa, useEquipe } from "../api/caixas";

// só nome e responsável: trocar o e-mail é remover e cadastrar de novo (o contrato não muda o e-mail)
export function EditarCaixa(p: { caixa: Caixa; aoFechar: () => void }) {
  const editar = useEditarCaixa();
  const equipe = useEquipe();
  const [nome, setNome] = useState(p.caixa.nome);
  const [responsavel, setResponsavel] = useState(p.caixa.responsavelId ?? "");
  const [aviso, setAviso] = useState<string>();

  const salvar = (e: React.FormEvent) => {
    e.preventDefault();
    if (!nome.trim()) return setAviso("Preencha o nome.");
    setAviso(undefined);
    editar.mutate(
      { id: p.caixa.id, nome: nome.trim(), responsavelId: responsavel || null },
      { onSuccess: p.aoFechar, onError: () => setAviso("Não foi possível salvar. Tente de novo.") },
    );
  };

  const idNome = `editar-nome-${p.caixa.id}`;
  const idResp = `editar-resp-${p.caixa.id}`;
  return (
    <form onSubmit={salvar} className="space-y-3 rounded-xl border p-3">
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-1">
          <Label htmlFor={idNome}>Nome da caixa</Label>
          <Input id={idNome} value={nome} onChange={(e) => setNome(e.target.value)} />
        </div>
        <div className="space-y-1">
          <Label htmlFor={idResp}>Advogado responsável</Label>
          <select
            id={idResp}
            value={responsavel}
            onChange={(e) => setResponsavel(e.target.value)}
            className="h-9 w-full rounded-lg border border-input bg-card px-2 text-sm"
          >
            <option value="">Ninguém em especial</option>
            {(equipe.data ?? []).map((u) => (
              <option key={u.id} value={u.id}>
                {u.nome}
              </option>
            ))}
          </select>
        </div>
      </div>
      {aviso !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {aviso}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" disabled={editar.isPending}>
          {editar.isPending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
    </form>
  );
}
