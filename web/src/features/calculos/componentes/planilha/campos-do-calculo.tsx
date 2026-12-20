import type { ComponentProps, ReactNode } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { CampoDoCalculo } from "../../api/planilha";
import { mascaraDeData, mascaraDeMes, mascaraDeMoeda } from "../../formatacao";
import type { ValorSimples } from "./valores";

/*
 * Um componente por tipo de campo do catálogo (spec 094, item 1). O rótulo, a ajuda, o fundamento
 * e o erro do servidor ficam sempre no mesmo lugar: o erro logo embaixo do campo que ele aponta.
 */
export type PropsDoCampo = {
  campo: CampoDoCalculo;
  id: string;
  valor: ValorSimples;
  erro: string | undefined;
  aoMudar: (v: ValorSimples) => void;
  rotulo?: string;
  // dentro de uma lista: o número da linha vai no nome lido pelo leitor de tela, não no rótulo visível
  linha?: number;
  // lido só pelo leitor de tela antes do rótulo (ex.: "Pena aplicada" antes de "Meses")
  contexto?: string | undefined;
};

function NaLinha({ linha }: { linha: number | undefined }) {
  return linha === undefined ? null : <span className="sr-only"> (linha {linha})</span>;
}

function Moldura(p: PropsDoCampo & { children: ReactNode; dica?: string | undefined }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={p.id} className="text-xs">
        {p.contexto !== undefined && <span className="sr-only">{p.contexto}, </span>}
        {p.rotulo ?? p.campo.rotulo}
        <NaLinha linha={p.linha} />
        {p.campo.obrigatorio && <span className="text-muted-foreground"> (obrigatório)</span>}
      </Label>
      {p.children}
      {p.campo.ajuda !== undefined && (
        <p className="text-[11px] text-muted-foreground">{p.campo.ajuda}</p>
      )}
      {(p.dica ?? p.campo.fonte) !== undefined && (
        <p className="text-[11px] text-muted-foreground">{p.dica ?? p.campo.fonte}</p>
      )}
      {p.erro !== undefined && (
        <p id={`${p.id}-erro`} className="text-xs text-destructive">
          {p.erro}
        </p>
      )}
    </div>
  );
}

type Extra = Omit<ComponentProps<"input">, "value" | "onChange" | "id">;

function Entrada(p: PropsDoCampo & { mascara?: (v: string) => string; extra?: Extra }) {
  const { mascara = (v: string) => v } = p;
  return (
    <Moldura {...p}>
      <Input
        id={p.id}
        name={p.id}
        value={typeof p.valor === "string" ? p.valor : ""}
        onChange={(e) => p.aoMudar(mascara(e.target.value))}
        aria-invalid={p.erro !== undefined}
        aria-describedby={p.erro !== undefined ? `${p.id}-erro` : undefined}
        className="h-9 tabular-nums"
        {...p.extra}
      />
    </Moldura>
  );
}

const soDigitos = (v: string) => v.replace(/[^\d-]/g, "");
const soNumero = (v: string) => v.replace(/[^\d,]/g, "");

export function CampoTexto(p: PropsDoCampo) {
  return <Entrada {...p} />;
}

export function CampoInteiro(p: PropsDoCampo) {
  return <Entrada {...p} mascara={soDigitos} extra={{ inputMode: "numeric" }} />;
}

export function CampoDecimal(p: PropsDoCampo) {
  return (
    <Entrada {...p} mascara={soNumero} extra={{ inputMode: "decimal", placeholder: "0,00" }} />
  );
}

export function CampoMoeda(p: PropsDoCampo) {
  return (
    <Entrada
      {...p}
      rotulo={`${p.rotulo ?? p.campo.rotulo} (R$)`}
      mascara={mascaraDeMoeda}
      extra={{
        inputMode: "numeric",
        placeholder: "R$ 0,00",
        className: "h-9 text-right tabular-nums",
      }}
    />
  );
}

export function CampoPercentual(p: PropsDoCampo) {
  return (
    <Entrada
      {...p}
      rotulo={`${p.rotulo ?? p.campo.rotulo} (%)`}
      mascara={soNumero}
      extra={{ inputMode: "decimal", placeholder: "0,00" }}
    />
  );
}

export function CampoData(p: PropsDoCampo) {
  return (
    <Entrada
      {...p}
      mascara={mascaraDeData}
      extra={{ inputMode: "numeric", placeholder: "dd/mm/aaaa" }}
    />
  );
}

export function CampoMes(p: PropsDoCampo) {
  return (
    <Entrada
      {...p}
      mascara={mascaraDeMes}
      extra={{ inputMode: "numeric", placeholder: "mm/aaaa" }}
    />
  );
}

export function CampoBooleano(p: PropsDoCampo) {
  return (
    <div className="space-y-1">
      <label htmlFor={p.id} className="flex items-center gap-2 text-sm">
        <input
          id={p.id}
          type="checkbox"
          checked={p.valor === true}
          onChange={(e) => p.aoMudar(e.target.checked)}
          aria-describedby={p.erro !== undefined ? `${p.id}-erro` : undefined}
          className="size-4 accent-canal-acento"
        />
        {p.rotulo ?? p.campo.rotulo}
        <NaLinha linha={p.linha} />
      </label>
      {p.campo.ajuda !== undefined && (
        <p className="pl-6 text-[11px] text-muted-foreground">{p.campo.ajuda}</p>
      )}
      {p.erro !== undefined && (
        <p id={`${p.id}-erro`} className="pl-6 text-xs text-destructive">
          {p.erro}
        </p>
      )}
    </div>
  );
}

export function CampoOpcao(p: PropsDoCampo) {
  const opcoes = p.campo.opcoes ?? [];
  const escolhida = opcoes.find((o) => o.valor === p.valor);
  return (
    <Moldura {...p} dica={escolhida?.fonte ?? p.campo.fonte}>
      <select
        id={p.id}
        name={p.id}
        value={typeof p.valor === "string" ? p.valor : ""}
        onChange={(e) => p.aoMudar(e.target.value)}
        aria-invalid={p.erro !== undefined}
        aria-describedby={p.erro !== undefined ? `${p.id}-erro` : undefined}
        className="h-9 w-full rounded-lg border border-input bg-card px-3 text-sm aria-invalid:border-destructive"
      >
        {escolhida === undefined && <option value="">Escolha uma opção</option>}
        {opcoes.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
    </Moldura>
  );
}
