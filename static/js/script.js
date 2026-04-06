function setUpFormAction(formId) {
    const form = document.getElementById(formId);
    
    if (!form) return; 

    form.addEventListener("submit", function(event) {
        event.preventDefault(); 

        const apiUrl = form.getAttribute("data-api");
        const resultBlockId = form.getAttribute("data-result");
        const resultBlock = document.getElementById(resultBlockId);

        const formData = new FormData(form);
        console.log(JSON.stringify(Object.fromEntries(formData)))
        fetch(apiUrl, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(Object.fromEntries(formData))
        })
        .then(response => response.json()) 
        .then(data => {
            const formattedHTML = data.answer.replace(/\n/g, "");
            resultBlock.innerHTML = formattedHTML;
            resultBlock.className = "alert alert-success mt-4";
        })
        .catch(error => {
            console.error("Помилка:", error);
            resultBlock.innerText = "Сталася помилка при зв'язку з сервером.";
        });
    });
}

setUpFormAction("lab1Task1Form");
setUpFormAction("lab1Task2Form");

setUpFormAction("lab2Task1Form");

setUpFormAction("lab3Task1Form");

setUpFormAction("lab4Task1Form");
setUpFormAction("lab4Task2Form");
setUpFormAction("lab4Task3Form");

setUpFormAction("lab5Task1Form");
setUpFormAction("lab5Task2Form");

setUpFormAction("lab6Task1Form");
