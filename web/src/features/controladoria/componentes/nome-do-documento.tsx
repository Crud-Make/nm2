import { cn } from "cn";
import { useId, useState, type KeyboardEvent } from "react";

import { Input } from "@/ui/input";

import { useTiposDeDocumento } from "../api/tipos-de-documento";

interface Props {
  valor: string;
  aoMudar: (nome: string) => void;
  aoConfirmar?: () => void;
  aoDesistir?: () => void;
  aoSair?: () => void;
  autoFocus?: boolean;
  pequeno?: boolean;
}

// nome do documento: digitado ou escolhido da lista tipo_documento; escolher usa o rótulo como nome e
// dá para completar ("Documento médico — laudo") (spec 074, cenário 5)
export function NomeDoDocumento(p: Props) {
  const tipos = useTiposDeDocumento();
  const [aberta, setAberta] = useState(false);
  const [ativo, setAtivo] = useState(-1);
  const id = useId();
  const termo = p.valor.trim().toLocaleLowerCase("pt-BR");
  const opcoes = (tipos.data ?? []).filter((t) =>
    t.rotulo.toLocaleLowerCase("pt-BR").includes(termo),
  );
  const escolher = (rotulo: string) => {
    p.aoMudar(rotulo);
    setAberta(false);
  };
  const teclas = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setAberta(true);
      setAtivo((a) => Math.min(a + 1, opcoes.length - 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setAtivo((a) => Math.max(a - 1, -1));
    } else if (e.key === "Enter" && aberta && opcoes[ativo] !== undefined) {
      e.preventDefault();
      escolher(opcoes[ativo].rotulo);
    } else if (e.key === "Enter") p.aoConfirmar?.();
    else if (e.key === "Escape" && aberta) setAberta(false);
    else if (e.key === "Escape") p.aoDesistir?.();
  };
  const mostrar = aberta && opcoes.length > 0;
  return (
    <div className="relative">
      <Input
        role="combobox"
        aria-label="Nome do documento"
        aria-expanded={mostrar}
        aria-controls={`${id}-lista`}
        aria-autocomplete="list"
        autoFocus={p.autoFocus}
        value={p.valor}
        placeholder="Digite ou escolha da lista"
        className={p.pequeno ? "h-7 text-xs" : undefined}
        onFocus={() => setAberta(true)}
        onChange={(e) => (
          p.aoMudar(e.target.value),
          setAberta(true),
          setAtivo(-1)
        )}
        onKeyDown={teclas}
        onBlur={() => (setAberta(false), p.aoSair?.())}
      />
      {mostrar && (
        <ul
          id={`${id}-lista`}
          role="listbox"
          aria-label="Tipos de documento"
          className="absolute z-50 mt-1 max-h-56 w-full overflow-y-auto rounded-lg border bg-card p-1 shadow-lg"
        >
          {opcoes.map((t, i) => (
            <li
              key={t.id}
              role="option"
              aria-selected={i === ativo}
              onMouseDown={(e) => (e.preventDefault(), escolher(t.rotulo))}
              className={cn(
                "cursor-pointer rounded-md px-2 py-1.5 text-sm",
                i === ativo ? "bg-pairar" : "hover:bg-pairar",
              )}
            >
              {t.rotulo}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
