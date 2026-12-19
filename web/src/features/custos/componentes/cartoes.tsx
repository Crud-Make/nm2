import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  useApagarCartao,
  useCartoes,
  useSalvarCartao,
  type Cartao,
} from "../api/custos";
import { EstadoDaConsulta, EstadoVazio } from "./comum";

const VENCIMENTO = /^(0[1-9]|1[0-2])\/\d{2}$/;

function FormDeCartao({
  cartao,
  aoFechar,
}: {
  cartao: Cartao | null;
  aoFechar: () => void;
}) {
  const salvar = useSalvarCartao();
  const [apelido, setApelido] = useState(cartao?.apelido ?? "");
  const [bandeira, setBandeira] = useState(cartao?.bandeira ?? "");
  const [ultimos4, setUltimos4] = useState(cartao?.ultimos4 ?? "");
  const [vencimento, setVencimento] = useState(cartao?.vencimento ?? "");
  const [observacao, setObservacao] = useState(cartao?.observacao ?? "");
  const [ativo, setAtivo] = useState(cartao?.ativo ?? true);
  const [aviso, setAviso] = useState<string | null>(null);

  function confirmar() {
    if (!apelido.trim()) return setAviso("Dê um apelido ao cartão.");
    if (ultimos4 && !/^\d{4}$/.test(ultimos4))
      return setAviso("Os últimos dígitos são 4 números.");
    if (vencimento && !VENCIMENTO.test(vencimento))
      return setAviso("Vencimento no formato MM/AA.");
    salvar.mutate(
      {
        id: cartao?.id,
        corpo: {
          apelido: apelido.trim(),
          ativo,
          bandeira: bandeira.trim() || undefined,
          ultimos4: ultimos4 || undefined,
          vencimento: vencimento || undefined,
          observacao: observacao.trim() || undefined,
        },
      },
      {
        onSuccess: aoFechar,
        onError: () => setAviso("Não deu para salvar. Tente de novo."),
      },
    );
  }

  return (
    <div className="space-y-3 rounded-md border p-4">
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-1">
          <Label htmlFor="apelido">Apelido</Label>
          <Input
            id="apelido"
            placeholder="Ex.: Nubank do escritório"
            value={apelido}
            onChange={(e) => setApelido(e.target.value)}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="bandeira">Bandeira</Label>
          <Input
            id="bandeira"
            placeholder="Visa, Mastercard…"
            value={bandeira}
            onChange={(e) => setBandeira(e.target.value)}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="ultimos4">Últimos 4 dígitos</Label>
          <Input
            id="ultimos4"
            inputMode="numeric"
            maxLength={4}
            autoComplete="off"
            value={ultimos4}
            onChange={(e) => setUltimos4(e.target.value.replace(/\D/g, ""))}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="vencimento">Vencimento</Label>
          <Input
            id="vencimento"
            placeholder="MM/AA"
            maxLength={5}
            value={vencimento}
            onChange={(e) => setVencimento(e.target.value)}
          />
        </div>
      </div>
      <div className="space-y-1">
        <Label htmlFor="obs-cartao">Observação</Label>
        <Input
          id="obs-cartao"
          value={observacao}
          onChange={(e) => setObservacao(e.target.value)}
        />
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={ativo}
          onChange={(e) => setAtivo(e.target.checked)}
        />
        Em uso
      </label>
      {aviso && (
        <p role="alert" className="text-sm text-destructive">
          {aviso}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
        <Button onClick={confirmar} disabled={salvar.isPending}>
          {salvar.isPending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
    </div>
  );
}

export function Cartoes() {
  const cartoes = useCartoes();
  const apagar = useApagarCartao();
  const [emEdicao, setEmEdicao] = useState<Cartao | "novo" | null>(null);

  return (
    <div className="space-y-4">
      <div className="flex items-start gap-3">
        <p className="text-sm text-muted-foreground">
          Registro de qual cartão paga cada serviço. Trocar aqui não troca a
          cobrança: para isso, entre no site do serviço.
        </p>
        <Button
          className="ml-auto shrink-0"
          onClick={() => setEmEdicao("novo")}
        >
          Novo cartão
        </Button>
      </div>
      {emEdicao && (
        <FormDeCartao
          key={emEdicao === "novo" ? "novo" : emEdicao.id}
          cartao={emEdicao === "novo" ? null : emEdicao}
          aoFechar={() => setEmEdicao(null)}
        />
      )}
      <EstadoDaConsulta consulta={cartoes} oQue="os cartões" />
      {cartoes.data?.length === 0 && (
        <EstadoVazio titulo="Nenhum cartão cadastrado">
          Cadastre os cartões para saber, num lugar só, o que cai em cada
          fatura.
        </EstadoVazio>
      )}
      {!!cartoes.data?.length && (
        <ul className="divide-y rounded-md border">
          {cartoes.data?.map((c) => (
            <li key={c.id} className="flex items-center gap-3 p-3 text-sm">
              <div className="min-w-0 flex-1">
                <p className="font-medium">
                  {c.apelido}
                  {!c.ativo && (
                    <span className="ml-2 text-xs text-muted-foreground">
                      fora de uso
                    </span>
                  )}
                </p>
                <p className="text-xs text-muted-foreground tabular-nums">
                  {[
                    c.bandeira,
                    c.ultimos4 && `final ${c.ultimos4}`,
                    c.vencimento && `vence ${c.vencimento}`,
                  ]
                    .filter(Boolean)
                    .join(" · ") || "Sem detalhes"}
                </p>
              </div>
              <Button variante="fantasma" onClick={() => setEmEdicao(c)}>
                Editar
              </Button>
              <Button
                variante="fantasma"
                className="text-destructive"
                disabled={apagar.isPending}
                onClick={() => {
                  if (
                    window.confirm(
                      `Remover ${c.apelido}? Os serviços dele ficam sem cartão.`,
                    )
                  )
                    apagar.mutate(c.id);
                }}
              >
                Remover
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
