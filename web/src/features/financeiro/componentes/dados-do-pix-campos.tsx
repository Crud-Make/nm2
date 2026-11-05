import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { TipoPix } from "../api/config";
import { MARCADORES } from "../previa-da-cobranca";
import { Escolha } from "./janela";

export interface CamposDoPix {
  escritorioNome: string;
  pixTipo: TipoPix;
  pixChave: string;
  pixFavorecido: string;
  pixBanco: string;
  modelo: string;
}

type Mudar = (parte: Partial<CamposDoPix>) => void;

const NOMES: readonly TipoPix[] = ["CNPJ", "CPF", "E-mail", "Telefone", "Chave aleatória"];
const TIPOS = NOMES.map((t) => ({ valor: t, rotulo: t }));

function Campo(p: {
  rotulo: string;
  valor: string;
  admin: boolean;
  aoMudar: (v: string) => void;
  dica?: string;
}) {
  return (
    <label className="flex flex-col gap-1 text-xs">
      {p.rotulo}
      <Input
        className="h-9"
        maxLength={200}
        disabled={!p.admin}
        placeholder={p.dica}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </label>
  );
}

function TipoEChave({ c, admin, mudar }: { c: CamposDoPix; admin: boolean; mudar: Mudar }) {
  return (
    <div className="grid grid-cols-[8rem_minmax(0,1fr)] gap-2">
      <Escolha
        rotulo="Tipo da chave"
        className="h-9"
        valor={c.pixTipo}
        opcoes={TIPOS}
        desligada={!admin}
        aoMudar={(v) => mudar({ pixTipo: v })}
      />
      <Campo
        rotulo="Chave PIX"
        valor={c.pixChave}
        admin={admin}
        aoMudar={(v) => mudar({ pixChave: v })}
      />
    </div>
  );
}

export function DadosDaChave({
  c,
  admin,
  mudar,
}: {
  c: CamposDoPix;
  admin: boolean;
  mudar: Mudar;
}) {
  return (
    <>
      <Campo
        rotulo="Nome do escritório (como aparece na mensagem)"
        valor={c.escritorioNome}
        admin={admin}
        aoMudar={(v) => mudar({ escritorioNome: v })}
      />
      <TipoEChave c={c} admin={admin} mudar={mudar} />
      <div className="grid grid-cols-2 gap-2">
        <Campo
          rotulo="Favorecido"
          dica="Em nome de quem"
          valor={c.pixFavorecido}
          admin={admin}
          aoMudar={(v) => mudar({ pixFavorecido: v })}
        />
        <Campo
          rotulo="Banco"
          valor={c.pixBanco}
          admin={admin}
          aoMudar={(v) => mudar({ pixBanco: v })}
        />
      </div>
    </>
  );
}

function Marcadores() {
  return (
    <>
      <ul className="flex flex-wrap gap-1" aria-label="Marcadores">
        {MARCADORES.map((m) => (
          <li
            key={m.chave}
            title={m.oQueE}
            className="rounded-full bg-muted px-2 py-0.5 font-mono text-xs text-muted-foreground"
          >
            {m.chave}
          </li>
        ))}
      </ul>
      <p className="text-xs text-muted-foreground">Linha com marcador sem dado sai da mensagem.</p>
    </>
  );
}

export function TextoDaCobranca(p: {
  c: CamposDoPix;
  admin: boolean;
  padrao: string;
  mudar: Mudar;
}) {
  return (
    <>
      <label className="flex flex-col gap-1 text-xs">
        <span className="flex items-center justify-between">
          Texto da cobrança
          {p.admin && (
            <Button
              variante="fantasma"
              className="h-6 px-2 text-xs"
              onClick={() => p.mudar({ modelo: p.padrao })}
            >
              Texto padrão
            </Button>
          )}
        </span>
        <textarea
          className="min-h-52 resize-none rounded-lg border border-input bg-card p-2 font-mono text-xs leading-relaxed"
          maxLength={4000}
          disabled={!p.admin}
          value={p.c.modelo}
          onChange={(e) => p.mudar({ modelo: e.target.value })}
        />
      </label>
      <Marcadores />
    </>
  );
}
