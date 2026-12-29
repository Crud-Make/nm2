import { useNavigate } from "@tanstack/react-router";
import type { MouseEvent, ReactNode } from "react";

interface Props {
  href?: string;
  className: string;
  children: ReactNode;
}

// navigate({ href }) e não <Link>: o tipo dele exige `to`, e o caminho com busca só se conhece na hora
function LinkDoSistema({ href, className, children }: Props) {
  const navegar = useNavigate();
  function abrir(e: MouseEvent) {
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return; // nova aba ou janela: o navegador cuida
    e.preventDefault();
    void navegar({ href });
  }
  return (
    <a href={href} onClick={abrir} className={className}>
      {children}
    </a>
  );
}

// o caminho do próprio sistema abre na mesma aba, sem recarregar; o endereço de fora, em outra (spec 113, item 15).
// Quem chama já filtrou: só http(s) ou caminho que começa com uma barra só
export function LinkDoCaco(p: Props) {
  if (p.href?.startsWith("/")) return <LinkDoSistema {...p} />;
  return (
    <a href={p.href} target="_blank" rel="noreferrer" className={p.className}>
      {p.children}
    </a>
  );
}
