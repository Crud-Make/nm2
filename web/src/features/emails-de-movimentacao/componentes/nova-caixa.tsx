import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCriarCaixa, useEquipe } from "../api/caixas";

export function NovaCaixa(p: { aoFechar: () => void }) {
  const criar = useCriarCaixa();
  const equipe = useEquipe();
  const [nome, setNome] = useState("");
  const [email, setEmail] = useState("");
  const [responsavel, setResponsavel] = useState("");
  const [aviso, setAviso] = useState<string>();

  const salvar = (e: React.FormEvent) => {
    e.preventDefault();
    if (!nome.trim() || !email.trim()) return setAviso("Preencha o nome e o e-mail.");
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim()))
      return setAviso("Esse e-mail não parece válido.");
    setAviso(undefined);
    criar.mutate(
      {
        nome: nome.trim(),
        emailOrigem: email.trim().toLowerCase(),
        ...(responsavel ? { responsavelId: responsavel } : {}),
      },
      {
        onSuccess: p.aoFechar,
        onError: (erro) =>
          setAviso(
            erro instanceof ErroDaApi && erro.status === 409
              ? "Esse e-mail já está cadastrado."
              : "Não foi possível cadastrar. Tente de novo.",
          ),
      },
    );
  };

  return (
    <form onSubmit={salvar} className="space-y-3 border-b px-4 py-4">
      <p className="text-sm text-muted-foreground">
        É o e-mail em que o tribunal já manda o aviso hoje. Depois de cadastrar, crie a regra de
        encaminhamento pelo passo a passo da linha.
      </p>
      <div className="grid gap-3 sm:grid-cols-3">
        <div className="space-y-1">
          <Label htmlFor="caixa-nome">Como você chama esta caixa</Label>
          <Input
            id="caixa-nome"
            value={nome}
            onChange={(e) => setNome(e.target.value)}
            placeholder="Ex: PJe do Dr. Pedro"
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="caixa-email">E-mail que recebe os avisos</Label>
          <Input
            id="caixa-email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="caixa-resp">Advogado responsável</Label>
          <select
            id="caixa-resp"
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
        <Button type="submit" disabled={criar.isPending}>
          {criar.isPending ? "Cadastrando…" : "Cadastrar"}
        </Button>
      </div>
    </form>
  );
}
