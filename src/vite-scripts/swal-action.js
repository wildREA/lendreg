import Swal from "sweetalert2";

window.confirmDeletion = async function confirmDeletion() {
    if (window.location.pathname === '/returns') {
        const result = await Swal.fire({
            title: "Are you sure?",
            text: "You won't be able to revert this!",
            icon: "warning",
            theme: "dark",
            showCancelButton: true,
            confirmButtonColor: "#3085d6",
            cancelButtonColor: "#d33",
            confirmButtonText: "Yes, delete it!",
            showClass: {
                popup: `
                    animate__animated
                    animate__fadeInUp
                    animate__faster
                `
            },
            hideClass: {
                popup: `
                    animate__animated
                    animate__fadeOutDown
                    animate__faster
                `
            }
        });
        
        if (result.isConfirmed) {
            await Swal.fire({
                title: "Deleted!",
                text: "Record has been deleted.",
                icon: "success",
                theme: "dark"
            });

            return true;
        }

        return false;
    }

    return false;
}
