//TODO: Delete old commented function
//General function for post requests 
export function makePostRequest(url, data, callback) {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", url, true);
    //xhr.setRequestHeader("Content-Type", "application/x-www-form-urlencoded");

    xhr.onreadystatechange = function () {
        if (this.readyState === XMLHttpRequest.DONE ) {
            if(this.status === 200){
            callback(JSON.parse(this.responseText));
            }else{
                alert("Error: responce status = " + this.status); 
            }
        }
    }

    xhr.send(data);
}

// Helper function to swap classes
export function swapClasses(element, remove, add) {
    element.classList.remove(remove);
    element.classList.add(add);
}

export function toggleBold() {
    const links = document.getElementById("profileLinks").children
    var url = window.location.href;
    for (const lnk of links) {

        if (url === lnk.href) {
            lnk.classList.add("fw-semibold");
        } else {
            lnk.classList.remove("fw-semibold");
        }
    }
}


