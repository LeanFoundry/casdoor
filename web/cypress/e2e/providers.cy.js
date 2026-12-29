describe("Test providers", () => {
  beforeEach(() => {
    cy.openConsole();
  });

  it("test providers", () => {
    cy.visitListPage("/providers");
    cy.get("#add-button", {timeout: 20000}).click();
    cy.location("pathname").should("not.eq", "/providers");
    cy.assertEditPageLoaded();
  });
});
