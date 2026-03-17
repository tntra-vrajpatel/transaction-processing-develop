package com.example.Query.Controller;
import com.example.Query.model.Student;
import com.example.Query.service.StuService;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

import org.springframework.stereotype.Component;

import java.util.List;

@RestController
public class StuController {
    StuService stuService;

    @GetMapping("/get")
    public List<stu>

}
