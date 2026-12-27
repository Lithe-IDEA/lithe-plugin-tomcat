package {{ field.groupId | package }};

import {{ field.api }}.servlet.annotation.WebServlet;
import {{ field.api }}.servlet.http.HttpServlet;
import {{ field.api }}.servlet.http.HttpServletRequest;
import {{ field.api }}.servlet.http.HttpServletResponse;
import java.io.IOException;

@WebServlet("/hello")
public class HelloServlet extends HttpServlet {
    @Override
    protected void doGet(HttpServletRequest request, HttpServletResponse response) throws IOException {
        response.setContentType("text/plain;charset=UTF-8");
        response.getWriter().println("Hello from the servlet!");
    }
}
