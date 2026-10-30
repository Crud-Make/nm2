// Login por fetch não recarrega a página, então o Chrome nem sempre oferece salvar a senha sozinho: a tela pede.
// O PasswordCredential lê os campos pelo name e pelo autocomplete do formulário.
declare global {
  interface Window {
    PasswordCredential?: new (formulario: HTMLFormElement) => Credential;
  }
}

export async function salvarSenhaNoNavegador(formulario: HTMLFormElement): Promise<void> {
  const Credencial = window.PasswordCredential;
  // Safari e Firefox não têm a API e já oferecem salvar pelo autocomplete
  if (!Credencial || !navigator.credentials) {
    return;
  }
  try {
    await navigator.credentials.store(new Credencial(formulario));
  } catch {
    // recusa da pessoa ou bloqueio do navegador não atrapalha o login
  }
}
