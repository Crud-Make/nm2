// decisão 011: a anonimização não cobre todo nome de terceiro; o aviso fica sempre à vista
export function AvisoDeTerceiros() {
  return (
    <p className="border-l-2 border-atencao pl-3 text-sm text-texto-2">
      Confira nomes de terceiros antes de usar a minuta. Ela é um rascunho para
      revisão e nunca vai sozinha ao cliente.
    </p>
  );
}
