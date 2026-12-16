package dtos



type RegisterClassDto struct {
    ClassName    string `json:"classname" binding:"required"`
    ClassCode    string `json:"classcode" binding:"required"`
    AcademicYear string `json:"academicyear" binding:"required"`
    Section      string `json:"section" binding:"required"`
    Shift        string `json:"shift" binding:"required"`

    TeacherId []uint `json:"teacher_id" binding:"required,min=1"`
}

type UpdateClassDto struct {
    ClassName    string `json:"classname" binding:"required"`
    ClassCode    string `json:"classcode" binding:"required"`
    AcademicYear string `json:"academicyear" binding:"required"`
    Section      string `json:"section" binding:"required"`
    Shift        string `json:"shift" binding:"required"`

    TeacherId []uint `json:"teacher_id" binding:"required,min=1"`
}
