import { cn } from "cn";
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
  // linha de lista em tabela: o rótulo fica no cabeçalho (só o leitor de tela o lê na linha, no computador)
  compacto?: boolean;
};

// o rótulo como aparece na tela: moeda e percentual levam a unidade
export function rotuloVisivel(campo: CampoDoCalculo, rotulo = campo.rotulo): string {
  if (campo.tipo === "moeda") return `${rotulo} (R$)`;
  if (campo.tipo === "percentual") return `${rotulo} (%)`;
  return rotulo;
}

function NaLinha({ linha }: { linha: number | undefined }) {
  return linha === undefined ? null : <span className="sr-only"> (linha {linha})</span>;
}

// na linha de tabela (celular) o "(obrigatório)" vira um asterisco; o leitor de tela lê a palavra
function Obrigatorio({ curto }: { curto: boolean }) {
  if (!curto) return <span className="text-muted-foreground"> (obrigatório)</span>;
  return (
    <span className="text-muted-foreground">
      <span aria-hidden>{"\u00a0*"}</span>
      <span className="sr-only"> (obrigatório)</span>
    </span>
  );
}

function Moldura(p: PropsDoCampo & { children: ReactNode; dica?: string | undefined }) {
  return (
    <div className="min-w-0 space-y-1.5">
      <Label htmlFor={p.id} className={p.compacto === true ? "text-xs sm:sr-only" : "text-xs"}>
        {p.contexto !== undefined && <span className="sr-only">{p.contexto}, </span>}
        {p.rotulo ?? p.campo.rotulo}
        <NaLinha linha={p.linha} />
        {p.campo.obrigatorio && <Obrigatorio curto={p.compacto === true} />}
      </Label>
      {p.children}
      {p.compacto !== true && <Ajuda {...p} />}
      {p.compacto === true && p.dica !== undefined && (
        <p className="text-[11px] text-muted-foreground">{p.dica}</p>
      )}
      {p.erro !== undefined && (
        <p id={`${p.id}-erro`} className="text-xs text-destructive">
          {p.erro}
        </p>
      )}
    </div>
  );
}

function Ajuda(p: PropsDoCampo & { dica?: string | undefined }) {
  return (
    <>
      {p.campo.ajuda !== undefined && (
        <p className="text-[11px] text-muted-foreground">{p.campo.ajuda}</p>
      )}
      {(p.dica ?? p.campo.fonte) !== undefined && (
        <p className="text-[11px] text-muted-foreground">{p.dica ?? p.campo.fonte}</p>
      )}
    </>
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
        {...p.extra}
        className={cn("h-9 tabular-nums", p.compacto === true && "px-2", p.extra?.className)}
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
      rotulo={rotuloVisivel(p.campo, p.rotulo)}
      mascara={mascaraDeMoeda}
      extra={{
        inputMode: "numeric",
        placeholder: "R$ 0,00",
        className: "text-right",
      }}
    />
  );
}

export function CampoPercentual(p: PropsDoCampo) {
  return (
    <Entrada
      {...p}
      rotulo={rotuloVisivel(p.campo, p.rotulo)}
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
        className={cn(
          "h-9 w-full min-w-0 truncate rounded-lg border border-input bg-card text-sm aria-invalid:border-destructive",
          p.compacto === true ? "px-2" : "px-3",
        )}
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
