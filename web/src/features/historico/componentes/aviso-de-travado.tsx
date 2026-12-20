// cliente com processamento travado: a trava vale no servidor de qualquer jeito, a tela só avisa
export function AvisoDeTravado() {
  return (
    <span className="ml-1 inline-block rounded bg-atencao-fundo px-1.5 text-xs font-medium text-atencao">
      Processamento travado: só administradores
    </span>
  );
}
